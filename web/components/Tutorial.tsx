"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Screen, { useProgram } from "./Screen";
import { initialState, reset, send, tick, type State } from "@/lib/pmon";

type StepId =
  | "build" | "run" | "read" | "sort" | "search" | "select"
  | "kill" | "pinned" | "confirm" | "renice" | "quit";

type Step = {
  id: StepId;
  num: string;
  title: string;
  body: React.ReactNode;
  keys?: string[];
};

const STEPS: Step[] = [
  {
    id: "build",
    num: "01 / BUILD",
    title: "One binary, no install script",
    body: "pmon needs Go 1.22 or newer and nothing else. No daemon to register, no configuration file to write.",
    keys: ["go build -o pmon ./cmd/pmon"],
  },
  {
    id: "run",
    num: "02 / RUN",
    title: "Start it",
    body: "Watching processes needs no privileges at all. The first frame reads zero CPU for everything: a delta needs two samples, and one second later the real numbers arrive.",
    keys: ["./pmon"],
  },
  {
    id: "read",
    num: "03 / READ",
    title: "Five columns, refreshed every second",
    body: (
      <>
        PID, user, CPU, memory, command. The arrow in the header marks which column is sorting and
        which way it runs. The <span className="kbd">&gt;</span> marks your selection.
      </>
    ),
  },
  {
    id: "sort",
    num: "04 / SORT",
    title: "Sort by anything",
    body: "Press the column's key, and again to reverse. CPU and memory open descending because you are hunting the biggest; PID, name and user open ascending because you are looking something up.",
    keys: ["c", "m", "p", "n", "u"],
  },
  {
    id: "search",
    num: "05 / SEARCH",
    title: "Filter while it keeps refreshing",
    body: (
      <>
        Type and the list narrows against the name, the full command and the owner. Every key is
        literal in this mode — <span className="kbd">k</span> types a k rather than raising a kill
        dialog.
      </>
    ),
    keys: ["/", "Esc", "Enter"],
  },
  {
    id: "select",
    num: "06 / SELECT",
    title: "The selection follows the process",
    body: "Rows reorder every second. Once you pick something the cursor follows that PID rather than that row, so the thing under your cursor stays the thing under your cursor.",
    keys: ["↑", "↓", "j"],
  },
  {
    id: "kill",
    num: "07 / SIGNAL",
    title: "Ask it to stop",
    body: (
      <>
        <span className="kbd">k</span> sends SIGTERM, the polite request a well-behaved process
        catches so it can flush its work. <span className="kbd">K</span> sends SIGKILL, which
        nothing can catch. Neither fires without a confirmation.
      </>
    ),
    keys: ["k", "K"],
  },
  {
    id: "pinned",
    num: "08 / SAFETY",
    title: "The target cannot drift",
    body: "The table keeps refreshing behind the dialog, and a process that spikes can jump into the row you were on. pmon holds the PID it captured when the dialog opened. Watch the list reorder — the aim does not move.",
  },
  {
    id: "confirm",
    num: "09 / CONFIRM",
    title: "Only then does it go",
    body: "The result comes back as a sentence, not an errno. If the system refuses, it says whether you need privileges or whether the process had already exited.",
    keys: ["s", "y", "Enter"],
  },
  {
    id: "renice",
    num: "10 / PRIORITY",
    title: "Or just make it yield",
    body: (
      <>
        Not everything needs killing. <span className="kbd">r</span> changes the nice value, from
        −20 (takes the CPU first) to 19 (yields to everything). Values outside that range are
        rejected in the dialog — the system call is never made with something it would refuse.
      </>
    ),
    keys: ["r"],
  },
  {
    id: "quit",
    num: "11 / QUIT",
    title: "And out",
    body: "That is the whole program. No modes beyond the ones you just used, and no help screen to open — the key line is always on the last row.",
    keys: ["q", "ctrl+c"],
  },
];

export default function Tutorial() {
  const stateRef = useRef<State>(initialState(6));
  const { version, changed } = useProgram(stateRef.current);
  const [active, setActive] = useState(0);
  const [shell, setShell] = useState(true);
  const stepRefs = useRef<Array<HTMLLIElement | null>>([]);
  const timers = useRef<Array<ReturnType<typeof setTimeout>>>([]);

  const clearTimers = useCallback(() => {
    timers.current.forEach(clearTimeout);
    timers.current = [];
  }, []);
  const later = useCallback((fn: () => void, ms: number) => {
    timers.current.push(setTimeout(fn, ms));
  }, []);

  /* Each step sets the whole state rather than nudging it, so scrolling
     backwards lands exactly where you were. */
  const play = useCallback(
    (id: StepId, reducedMotion: boolean) => {
      clearTimers();
      const s = stateRef.current;
      reset(s);

      const type = (text: string, done: () => void) => {
        if (reducedMotion) {
          s.shell = [`<span class="prompt">$</span> ${text}`];
          changed();
          done();
          return;
        }
        let i = 0;
        const step = () => {
          i++;
          s.shell = [
            `<span class="prompt">$</span> ${text.slice(0, i)}<span class="cursor"> </span>`,
          ];
          changed();
          if (i < text.length) later(step, 34);
          else later(() => { s.shell = [`<span class="prompt">$</span> ${text}`]; changed(); done(); }, 420);
        };
        step();
      };

      switch (id) {
        case "build":
          setShell(true);
          type("go build -o pmon ./cmd/pmon", () => {
            s.shell = [
              '<span class="prompt">$</span> go build -o pmon ./cmd/pmon',
              '<span class="foot">(no output — it worked)</span>',
            ];
            changed();
          });
          break;
        case "run":
          setShell(true);
          type("./pmon", () => {
            s.shell = null;
            s.zeroed = true;      // the opening frame has no delta to show
            setShell(false);
            changed();
          });
          break;
        case "read":
          setShell(false);
          break;
        case "sort":
          setShell(false);
          send(s, "m");
          break;
        case "search": {
          setShell(false);
          send(s, "/");
          const letters = "zen".split("");
          if (reducedMotion) letters.forEach((l) => send(s, l));
          else letters.forEach((l, i) => later(() => { send(s, l); changed(); }, 260 * (i + 1)));
          break;
        }
        case "select":
          setShell(false);
          send(s, "ArrowDown");
          send(s, "ArrowDown");
          break;
        case "kill":
          setShell(false);
          send(s, "k");
          break;
        case "pinned":
          setShell(false);
          send(s, "k");
          if (reducedMotion) tick(s);
          else {
            const beat = (n: number) => {
              if (n > 6) return;
              later(() => { tick(s); changed(); beat(n + 1); }, 900);
            };
            beat(1);
          }
          break;
        case "confirm":
          setShell(false);
          send(s, "k");
          if (reducedMotion) send(s, "Enter");
          else later(() => { send(s, "Enter"); changed(); }, 700);
          break;
        case "renice":
          setShell(false);
          send(s, "r");
          if (reducedMotion) send(s, "5");
          else later(() => { send(s, "5"); changed(); }, 650);
          break;
        case "quit":
          setShell(true);
          s.shell = [
            '<span class="prompt">$</span> ./pmon',
            '<span class="foot">…</span>',
            '<span class="prompt">$</span> <span class="cursor"> </span>',
          ];
          break;
      }
      changed();
    },
    [changed, clearTimers, later]
  );

  useEffect(() => {
    const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    play(STEPS[0].id, reducedMotion);

    const io = new IntersectionObserver(
      (entries) => {
        entries.forEach((en) => {
          if (!en.isIntersecting) return;
          const i = stepRefs.current.indexOf(en.target as HTMLLIElement);
          if (i < 0) return;
          setActive((prev) => {
            if (prev !== i) play(STEPS[i].id, reducedMotion);
            return i;
          });
        });
      },
      { rootMargin: "-45% 0px -45% 0px", threshold: 0 }
    );
    stepRefs.current.forEach((el) => el && io.observe(el));
    return () => {
      io.disconnect();
      clearTimers();
    };
  }, [play, clearTimers]);

  return (
    <section className="tutorial" id="tutorial">
      <div className="wrap">
        <div className="sec-head">
          <span className="tag">The whole program, in order</span>
          <h2>Scroll once and you have used it</h2>
          <p>
            The terminal stays with you the whole way down. Every step drives it — the same keys,
            the same dialogs, the same messages you get on your own machine.
          </p>
        </div>

        <div className="tut-grid">
          <ol className="steps">
            {STEPS.map((s, i) => (
              <li
                key={s.id}
                className={`step${i === active ? " on" : ""}`}
                ref={(el) => { stepRefs.current[i] = el; }}
              >
                <span className="num">{s.num}</span>
                <h3>{s.title}</h3>
                <p>{s.body}</p>
                {s.keys && (
                  <div className="keys">
                    {s.keys.map((k) => (
                      <span className="kbd" key={k}>{k}</span>
                    ))}
                  </div>
                )}
              </li>
            ))}
          </ol>

          <div className="tut-sticky">
            <div className="stick">
              <Screen
                state={stateRef.current}
                version={version}
                title={shell ? "zsh — pmon" : "pmon — 12 processes"}
              />
              <div className="stick-meta">
                <span>{String(active + 1).padStart(2, "0")} / {STEPS.length}</span>
                <span className="progress">
                  <i style={{ width: `${((active + 1) / STEPS.length) * 100}%` }} />
                </span>
                <span>{STEPS[active].id}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
