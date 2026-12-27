/**
 * The program, as a module.
 *
 * This renders exactly what pmon renders: the same columns, the same dialogs,
 * the same messages. The hero runs it under your keys and the tutorial runs it
 * under the scroll, but there is only one implementation of the behaviour.
 */

export type Proc = {
  pid: number;
  user: string;
  name: string;
  cmd: string;
  cpu: number;
  mem: number;
  nice: number;
};

export type SortKey = "cpu" | "mem" | "pid" | "name" | "user";
export type Mode = "normal" | "search" | "kill" | "renice";

const BLOCKS = ["▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"];

const SEED: ReadonlyArray<Proc> = [
  { pid: 64866, user: "afonsopm", name: "plugin-container", cmd: "/Applications/Zen.app/…/plugin-container", cpu: 22.4, mem: 3.7, nice: 0 },
  { pid: 505, user: "afonsopm", name: "iTerm2", cmd: "/Applications/iTerm.app/Contents/MacOS/iTerm2", cpu: 21.2, mem: 0.7, nice: 0 },
  { pid: 573, user: "afonsopm", name: "Zen GPU Helper", cmd: "/Applications/Zen.app/…/Zen GPU Helper", cpu: 20.9, mem: 1.4, nice: 0 },
  { pid: 485, user: "afonsopm", name: "zen", cmd: "/Applications/Zen.app/Contents/MacOS/zen", cpu: 14.8, mem: 3.6, nice: 0 },
  { pid: 76746, user: "afonsopm", name: "AddressBookSourceSync", cmd: "/System/Library/…/AddressBookSourceSync", cpu: 12.6, mem: 0.1, nice: 5 },
  { pid: 53703, user: "afonsopm", name: "python", cmd: "python", cpu: 9.5, mem: 2.5, nice: 0 },
  { pid: 1079, user: "afonsopm", name: "VTDecoderXPCService", cmd: "/System/Library/…/VTDecoderXPCService", cpu: 4.5, mem: 0.7, nice: 0 },
  { pid: 1071, user: "afonsopm", name: "Wallspace", cmd: "/Applications/Wallspace.app/Contents/MacOS/Wallspace", cpu: 3.7, mem: 0.3, nice: 0 },
  { pid: 764, user: "root", name: "Slack Helper", cmd: "/Applications/Slack.app/…/Slack Helper", cpu: 2.1, mem: 1.9, nice: 0 },
  { pid: 499, user: "root", name: "sharingd", cmd: "/usr/libexec/sharingd", cpu: 0.4, mem: 0.2, nice: 0 },
  { pid: 473, user: "root", name: "trustd", cmd: "/usr/libexec/trustd --agent", cpu: 0.2, mem: 0.1, nice: 0 },
  { pid: 171, user: "root", name: "loginwindow", cmd: "/System/Library/CoreServices/loginwindow.app/…", cpu: 0.1, mem: 0.2, nice: 0 },
];

export const seedProcs = (): Proc[] => SEED.map((p) => ({ ...p }));

const COLS: Record<SortKey, string> = {
  cpu: "CPU%",
  mem: "MEM%",
  pid: "PID",
  name: "COMMAND",
  user: "USER",
};

export const clamp = (v: number, lo: number, hi: number) => (v < lo ? lo : v > hi ? hi : v);

export function block(pct: number): string {
  const i = Math.round((clamp(pct, 0, 100) / 100) * (BLOCKS.length - 1));
  return BLOCKS[i];
}

/** Right-aligned on a fixed 0..100 scale, the same rules the ring buffer uses. */
export function spark(hist: number[], width: number): string {
  let out = "";
  for (let i = 0; i < width - hist.length; i++) out += " ";
  for (let j = Math.max(0, hist.length - width); j < hist.length; j++) out += block(hist[j]);
  return out;
}

function pad(s: string | number, n: number, right = false): string {
  let v = String(s);
  while (v.length < n) v = right ? " " + v : v + " ";
  return v;
}

function esc(s: string): string {
  return s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
}

export type State = {
  procs: Proc[];
  key: SortKey;
  desc: boolean;
  filter: string;
  mode: Mode;
  cursor: number;
  selectedPid: number;
  pinned: boolean;
  target: Proc | null;
  signal: string;
  niceInput: string;
  dialogError: string;
  status: string;
  hist: number[];
  rows: number;
  /** When set we are at a shell prompt rather than inside the program. */
  shell: string[] | null;
  /** The opening snapshot, before any delta exists to report. */
  zeroed: boolean;
};

export function initialState(rows = 7): State {
  return {
    procs: seedProcs(),
    key: "cpu",
    desc: true,
    filter: "",
    mode: "normal",
    cursor: 0,
    selectedPid: 0,
    pinned: false,
    target: null,
    signal: "",
    niceInput: "",
    dialogError: "",
    status: "",
    hist: [4, 6, 5, 9, 7, 12, 10, 14, 11, 13],
    rows,
    shell: null,
    zeroed: false,
  };
}

export function visible(s: State): Proc[] {
  const f = s.filter.toLowerCase();
  const list = s.procs.filter((p) =>
    f ? `${p.name} ${p.cmd} ${p.user}`.toLowerCase().includes(f) : true
  );
  list.sort((a, b) => {
    let o = 0;
    if (s.key === "cpu") o = s.zeroed ? 0 : a.cpu - b.cpu;
    else if (s.key === "mem") o = a.mem - b.mem;
    else if (s.key === "pid") o = a.pid - b.pid;
    else if (s.key === "name") o = a.name.localeCompare(b.name);
    else if (s.key === "user") o = a.user.localeCompare(b.user);
    if (o !== 0) return s.desc ? -o : o;
    return a.pid - b.pid; // stable tiebreak, as the program does
  });
  return list;
}

function reselect(s: State, list: Proc[]): void {
  if (!list.length) {
    s.cursor = 0;
    s.selectedPid = 0;
    return;
  }
  if (!s.pinned) {
    s.cursor = 0;
    s.selectedPid = list[0].pid;
    return;
  }
  let at = list.findIndex((p) => p.pid === s.selectedPid);
  if (at < 0) at = Math.min(s.cursor, list.length - 1);
  s.cursor = Math.max(0, at);
  s.selectedPid = list[s.cursor].pid;
}

function boxLines(lines: string[], cls: string, width: number): string[] {
  const w = Math.max(18, Math.min(width - 2, 54));
  const out = [`<span class="${cls}">╭${"─".repeat(w)}╮</span>`];
  for (const l of lines) {
    out.push(`<span class="${cls}">│ ${pad(l.slice(0, w - 2), w - 1)}│</span>`);
  }
  out.push(`<span class="${cls}">╰${"─".repeat(w)}╯</span>`);
  return out;
}

/**
 * Centers a dialog over the screen and dims the rest, as the program does: the
 * dialog never pushes the table around.
 */
function overlay(base: string[], box: string[], cap: number): string[] {
  const text = (html: string) =>
    html.replace(/<[^>]+>/g, "").replace(/&lt;/g, "<").replace(/&gt;/g, ">").replace(/&amp;/g, "&");
  const dim = (s: string) => `<span class="foot">${esc(s)}</span>`;

  const boxWidth = text(box[0]).length;
  const left = Math.max(0, Math.floor((cap - boxWidth) / 2));
  const top = Math.max(0, Math.floor((base.length - box.length) / 2));
  return base.map((line, i) => {
    const plain = text(line);
    const row = box[i - top];
    if (row === undefined) return dim(plain);
    return dim(pad(plain.slice(0, left), left)) + row + dim(plain.slice(left + boxWidth));
  });
}

/** Renders the screen to HTML. `cap` is how many characters actually fit. */
export function render(s: State, cap: number): string {
  if (s.shell) return s.shell.join("\n");

  const list = visible(s);
  reselect(s, list);
  const full = cap >= 84;
  const wide = cap >= 52;

  const total = s.procs.reduce((a, p) => a + p.cpu, 0);
  const sys = s.zeroed ? 0 : Math.min(99, total / 1.9);

  const arrow = s.desc ? "↓" : "↑";
  const head = (label: string) => (label === COLS[s.key] ? `${label} ${arrow}` : `${label}  `);

  const lines: string[] = [];
  let dialog: string[] = [];
  let h1 =
    `CPU ${pad(sys.toFixed(1), 5, true)}% ` +
    `<span class="val">${spark(s.zeroed ? [0] : s.hist, full ? 10 : 4)}</span>` +
    `  MEM  69.2% <span class="val">${full ? "▅▅▅▅▅▄▄▅▅▅" : "▅▅▅▅"}</span>`;
  if (full) h1 += " (16.6 GiB / 24.0 GiB)";
  lines.push(`<span class="hdr">${h1}</span>`);

  if (s.mode === "search") {
    lines.push(`<span class="val">Search: ${esc(s.filter)}<span class="cursor">▏</span></span>`);
  }
  if (s.mode === "kill" && s.target) {
    dialog = boxLines(
      full
        ? [
            `Confirm ${s.signal}`,
            `PID: ${s.target.pid}  User: ${s.target.user}`,
            `Command: ${s.target.cmd}`,
            "y/Enter confirms • any other key cancels",
          ]
        : [
            `Confirm ${s.signal}`,
            `PID: ${s.target.pid}`,
            `User: ${s.target.user}`,
            `Command: ${s.target.name}`,
            "y/Enter confirms",
            "any other key cancels",
          ],
      "warn",
      cap
    );
  }
  if (s.mode === "renice" && s.target) {
    const rl = [
      `Renice PID ${s.target.pid}`,
      `Current value: ${s.target.nice}`,
      `New value [-20, 19]: ${s.niceInput}▏`,
    ];
    if (s.dialogError) rl.push(s.dialogError);
    rl.push(full ? "Enter applies • Esc cancels" : "Enter applies");
    if (!full) rl.push("Esc cancels");
    dialog = boxLines(rl, "val", cap);
  }

  const header = full
    ? pad(head("PID"), 9, true) + " " + pad(head("USER"), 11) + pad(head("CPU%"), 7, true) +
      pad(head("MEM%"), 8, true) + " " + head("COMMAND")
    : wide
      ? pad(head("PID"), 7, true) + " " + pad(head("USER"), 10) + pad(head("CPU%"), 7, true) +
        pad(head("MEM%"), 7, true) + " " + head("COMMAND")
      : pad(head("PID"), 7, true) + pad(head("CPU%"), 7, true) + pad(head("MEM%"), 7, true) +
        " " + head("COMMAND");
  lines.push(`<span class="hdr">${header}</span>`);

  const show = Math.min(s.rows, list.length);
  for (let r = 0; r < show; r++) {
    const p = list[r];
    const cpu = s.zeroed ? 0 : p.cpu;
    let row = full
      ? pad(p.pid, 8, true) + " " + pad(p.user, 11) + pad(cpu.toFixed(1), 6, true) +
        pad(p.mem.toFixed(1), 8, true) + " " + p.cmd
      : wide
        ? pad(p.pid, 6, true) + " " + pad(p.user, 10) + pad(cpu.toFixed(1), 6, true) +
          pad(p.mem.toFixed(1), 7, true) + " " + p.name
        : pad(p.pid, 6, true) + pad(cpu.toFixed(1), 7, true) + pad(p.mem.toFixed(1), 7, true) +
          " " + p.name;
    row = row.slice(0, cap - 1);
    lines.push(r === s.cursor ? `<span class="sel">&gt;${esc(row)}</span>` : ` ${esc(row)}`);
  }
  if (!list.length) {
    lines.push(
      `<span class="foot">${s.filter ? "No processes match the filter." : "No processes found."}</span>`
    );
  }

  let status = `${list.length} processes`;
  if (s.filter) {
    status = full
      ? `${list.length} of ${s.procs.length} processes • filter: "${s.filter}"`
      : `${list.length} of ${s.procs.length} • "${s.filter}"`;
  }
  if (s.status) status = s.status;
  lines.push(`<span class="foot">${esc(status.slice(0, cap - 1))}</span>`);
  lines.push(
    `<span class="foot wrapline">${
      full
        ? "↑↓/j move • k SIGTERM K SIGKILL r renice • c/m/p/n/u sort • / search • q quit"
        : "↑↓/j move • k/K signal • r renice • c/m/p/n/u sort • / search • q quit"
    }</span>`
  );

  return (dialog.length ? overlay(lines, dialog, cap) : lines).join("\n");
}

function sortBy(s: State, key: SortKey): void {
  if (s.key === key) s.desc = !s.desc;
  else {
    s.key = key;
    s.desc = key === "cpu" || key === "mem";
  }
  s.status = "";
}

/** Applies one keypress, mutating the state exactly as the program would. */
export function send(s: State, k: string): void {
  if (s.shell) return;
  s.status = "";

  if (s.mode === "search") {
    if (k === "Escape") { s.filter = ""; s.mode = "normal"; }
    else if (k === "Enter") s.mode = "normal";
    else if (k === "Backspace") s.filter = s.filter.slice(0, -1);
    else if (k.length === 1) s.filter += k;   // every key is literal here
    return;
  }

  if (s.mode === "kill") {
    if (k === "y" || k === "Enter") {
      const t = s.target!;                    // captured when the dialog opened
      s.procs = s.procs.filter((p) => p.pid !== t.pid);
      s.status = `Sent ${s.signal} to process ${t.pid}.`;
      s.pinned = false;
    } else {
      s.status = "Cancelled.";
    }
    s.mode = "normal";
    s.target = null;
    return;
  }

  if (s.mode === "renice") {
    if (k === "Escape") {
      s.mode = "normal"; s.target = null; s.niceInput = ""; s.dialogError = "";
    } else if (k === "Backspace") {
      s.niceInput = s.niceInput.slice(0, -1); s.dialogError = "";
    } else if (k === "Enter") {
      const v = parseInt(s.niceInput, 10);
      if (s.niceInput === "" || isNaN(v) || v < -20 || v > 19) {
        s.dialogError = "Value out of range [-20, 19].";
      } else {
        s.target!.nice = v;
        s.status = `Changed priority of ${s.target!.pid} to ${v}.`;
        s.mode = "normal"; s.target = null; s.niceInput = ""; s.dialogError = "";
      }
    } else if (/^[-0-9]$/.test(k)) {
      s.niceInput += k; s.dialogError = "";
    }
    return;
  }

  const list = visible(s);
  let move = 0;
  if (k === "ArrowDown" || k === "j") move = 1;
  else if (k === "ArrowUp") move = -1;
  else if (k === "PageDown") move = 5;
  else if (k === "PageUp") move = -5;
  else if (k === "Home") { s.cursor = 0; s.pinned = true; }
  else if (k === "End") { s.cursor = list.length - 1; s.pinned = true; }
  else if (k === "c") sortBy(s, "cpu");
  else if (k === "m") sortBy(s, "mem");
  else if (k === "p") sortBy(s, "pid");
  else if (k === "n") sortBy(s, "name");
  else if (k === "u") sortBy(s, "user");
  else if (k === "/") s.mode = "search";
  else if ((k === "k" || k === "K") && list.length) {
    s.target = list[Math.min(s.cursor, list.length - 1)];
    s.signal = k === "K" ? "SIGKILL" : "SIGTERM";
    s.mode = "kill";
  } else if (k === "r" && list.length) {
    s.target = list[Math.min(s.cursor, list.length - 1)];
    s.niceInput = ""; s.dialogError = ""; s.mode = "renice";
  } else if (k === "q") {
    s.status = "q quits the real program. This one stays.";
  }

  if (move) {
    s.pinned = true;
    s.cursor = clamp(s.cursor + move, 0, Math.max(0, list.length - 1));
  }
  if (s.pinned) {
    const l2 = visible(s);
    if (l2.length) {
      s.cursor = clamp(s.cursor, 0, l2.length - 1);
      s.selectedPid = l2[s.cursor].pid;
    }
  }
}

/** Values drift the way a real machine's do, so no table ever looks posed. */
export function tick(s: State): void {
  if (s.shell || s.zeroed) return;
  for (const p of s.procs) {
    p.cpu = clamp(p.cpu + (Math.random() - 0.48) * 5, 0.1, 46);
    p.mem = clamp(p.mem + (Math.random() - 0.5) * 0.2, 0.1, 9);
  }
  s.hist.push(Math.min(99, s.procs.reduce((a, p) => a + p.cpu, 0) / 1.9));
  if (s.hist.length > 10) s.hist.shift();
}

export function reset(s: State): void {
  Object.assign(s, initialState(s.rows));
}
