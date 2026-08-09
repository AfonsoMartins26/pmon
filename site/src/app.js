(function () {
  "use strict";

  var reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  var BLOCKS = ["▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"];

  function token(name) {
    return getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  }
  function block(pct) {
    var i = Math.round((Math.max(0, Math.min(100, pct)) / 100) * (BLOCKS.length - 1));
    return BLOCKS[i];
  }
  function spark(hist, width) {
    var out = "";
    for (var i = 0; i < width - hist.length; i++) out += " ";
    for (var j = Math.max(0, hist.length - width); j < hist.length; j++) out += block(hist[j]);
    return out;
  }
  function pad(s, n, right) {
    s = String(s);
    while (s.length < n) s = right ? " " + s : s + " ";
    return s;
  }
  function esc(s) {
    return String(s).replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
  }
  function clamp(v, lo, hi) { return v < lo ? lo : v > hi ? hi : v; }
  function lerp(a, b, t) { return a + (b - a) * t; }

  /* ================= section marks : one source of truth for scroll ========= */

  var marks = [];
  function measure() {
    marks = [];
    var nodes = document.querySelectorAll(".col-label");
    for (var i = 0; i < nodes.length; i++) {
      var band = nodes[i].closest(".band");
      var last = nodes[i].childNodes[nodes[i].childNodes.length - 1];
      marks.push({ top: band.offsetTop, name: (last.textContent || "").trim() });
    }
  }

  var progress = 0;   /* 0..1 down the page                                   */
  var section = 0;    /* index of the band currently under the header         */
  var sectionT = 0;   /* 0..1 progress through that band                      */

  function readScroll() {
    var max = document.documentElement.scrollHeight - window.innerHeight;
    progress = max > 0 ? clamp(window.scrollY / max, 0, 1) : 0;

    var y = window.scrollY + window.innerHeight * 0.42;
    section = 0;
    for (var i = 0; i < marks.length; i++) if (y >= marks[i].top) section = i;
    var start = marks[section] ? marks[section].top : 0;
    var end = marks[section + 1] ? marks[section + 1].top : document.documentElement.scrollHeight;
    sectionT = end > start ? clamp((y - start) / (end - start), 0, 1) : 0;
  }

  /* ================= instrument bar ======================================== */

  var barCpu = document.getElementById("barCpu");
  var barMem = document.getElementById("barMem");
  var barCpuSpark = document.getElementById("barCpuSpark");
  var barMemSpark = document.getElementById("barMemSpark");
  var barWhere = document.getElementById("barWhere");
  var WIDTH = 8;
  var cpuHist = [], memHist = [], lastBucket = -1;

  function paintBar() {
    var cpu = 4 + progress * 92;
    var mem = 22 + progress * 55;
    barCpu.textContent = cpu.toFixed(1) + "%";
    barMem.textContent = mem.toFixed(1) + "%";

    /* One sample per stretch of travel: the buffer fills as you read. */
    var bucket = Math.floor(progress * WIDTH * 2);
    if (bucket !== lastBucket) {
      lastBucket = bucket;
      cpuHist.push(cpu); memHist.push(mem);
      if (cpuHist.length > WIDTH) cpuHist.shift();
      if (memHist.length > WIDTH) memHist.shift();
      barCpuSpark.textContent = spark(cpuHist, WIDTH);
      barMemSpark.textContent = spark(memHist, WIDTH);
    }
    barWhere.textContent = marks[section] ? marks[section].name : "";
  }

  /* ================= a terminal you can drive ==============================
     One component, several instances. The hero gets the whole key map; each
     section mounts a smaller one wired to the thing that section explains. */

  var SEED = [
    [64866, "afonsopm", "plugin-container", "/Applications/Zen.app/…/plugin-container", 22.4, 3.7, 0],
    [505, "afonsopm", "iTerm2", "/Applications/iTerm.app/Contents/MacOS/iTerm2", 21.2, 0.7, 0],
    [573, "afonsopm", "Zen GPU Helper", "/Applications/Zen.app/…/Zen GPU Helper", 20.9, 1.4, 0],
    [485, "afonsopm", "zen", "/Applications/Zen.app/Contents/MacOS/zen", 14.8, 3.6, 0],
    [76746, "afonsopm", "AddressBookSourceSync", "/System/Library/…/AddressBookSourceSync", 12.6, 0.1, 5],
    [53703, "afonsopm", "python", "python", 9.5, 2.5, 0],
    [1079, "afonsopm", "VTDecoderXPCService", "/System/Library/…/VTDecoderXPCService", 4.5, 0.7, 0],
    [1071, "afonsopm", "Wallspace", "/Applications/Wallspace.app/Contents/MacOS/Wallspace", 3.7, 0.3, 0],
    [764, "root", "Slack Helper", "/Applications/Slack.app/…/Slack Helper", 2.1, 1.9, 0],
    [499, "root", "sharingd", "/usr/libexec/sharingd", 0.4, 0.2, 0],
    [473, "root", "trustd", "/usr/libexec/trustd --agent", 0.2, 0.1, 0],
    [171, "root", "loginwindow", "/System/Library/CoreServices/loginwindow.app/…", 0.1, 0.2, 0]
  ];
  function seedProcs() {
    return SEED.map(function (p) {
      return { pid: p[0], user: p[1], name: p[2], cmd: p[3], cpu: p[4], mem: p[5], nice: p[6] };
    });
  }

  var COLS = { cpu: "CPU%", mem: "MEM%", pid: "PID", name: "COMMAND", user: "USER" };

  function Term(screen, cfg) {
    cfg = cfg || {};
    var S = {
      procs: cfg.procs || seedProcs(),
      key: cfg.key || "cpu", desc: cfg.desc !== false,
      filter: cfg.filter || "", mode: "normal",
      cursor: 0, selectedPid: 0, pinned: false,
      target: null, signal: "", niceInput: "", dialogError: "",
      status: "", hist: [], rows: cfg.rows || 7
    };

    var pre = document.createElement("pre");
    screen.textContent = "";
    screen.appendChild(pre);

    var gauge = null;
    function capacity() {
      if (!gauge) {
        gauge = document.createElement("span");
        gauge.setAttribute("aria-hidden", "true");
        gauge.textContent = "0123456789";
        gauge.style.cssText = "position:absolute;visibility:hidden;white-space:pre";
        screen.appendChild(gauge);
      }
      var per = gauge.getBoundingClientRect().width / 10;
      if (!per) return 96;
      var cs = getComputedStyle(screen);
      var inner = screen.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
      return Math.max(24, Math.floor(inner / per));
    }

    function visible() {
      var f = S.filter.toLowerCase();
      var list = S.procs.filter(function (p) {
        if (!f) return true;
        return (p.name + " " + p.cmd + " " + p.user).toLowerCase().indexOf(f) >= 0;
      });
      var k = S.key, desc = S.desc;
      list.sort(function (a, b) {
        var o = 0;
        if (k === "cpu") o = a.cpu - b.cpu;
        else if (k === "mem") o = a.mem - b.mem;
        else if (k === "pid") o = a.pid - b.pid;
        else if (k === "name") o = a.name.localeCompare(b.name);
        else if (k === "user") o = a.user.localeCompare(b.user);
        if (o !== 0) return desc ? -o : o;
        return a.pid - b.pid;    /* stable tiebreak, as the program does */
      });
      return list;
    }

    function reselect(list) {
      if (!list.length) { S.cursor = 0; S.selectedPid = 0; return; }
      if (!S.pinned) { S.cursor = 0; S.selectedPid = list[0].pid; return; }
      var at = -1;
      for (var i = 0; i < list.length; i++) if (list[i].pid === S.selectedPid) { at = i; break; }
      if (at < 0) at = Math.min(S.cursor, list.length - 1);
      S.cursor = Math.max(0, at);
      S.selectedPid = list[S.cursor].pid;
    }

    function box(lines, cls, width) {
      var w = Math.max(18, Math.min(width - 2, 54));
      var o = ['<span class="' + cls + '">╭' + "─".repeat(w) + "╮</span>"];
      for (var i = 0; i < lines.length; i++) {
        o.push('<span class="' + cls + '">│ ' + pad(lines[i].slice(0, w - 2), w - 1) + "│</span>");
      }
      o.push('<span class="' + cls + '">╰' + "─".repeat(w) + "╯</span>");
      return o;
    }

    function draw() {
      var list = visible();
      reselect(list);
      var cap = capacity();
      var full = cap >= 84, wide = cap >= 52;

      var sys = 0;
      for (var i = 0; i < S.procs.length; i++) sys += S.procs[i].cpu;
      sys = Math.min(99, sys / 1.9);

      var arrow = S.desc ? "↓" : "↑";
      function head(label, key) {
        var txt = label === COLS[S.key] ? label + " " + arrow : label + "  ";
        if (!cfg.clickHeader || !key) return txt;
        return '<span class="colbtn" data-col="' + key + '" role="button" tabindex="0">' + txt + "</span>";
      }

      var lines = [];
      var h1 = "CPU " + pad(sys.toFixed(1), 5, true) + "% " +
        '<span class="val">' + spark(S.hist, full ? 10 : 4) + "</span>" +
        "  MEM  69.2% " + '<span class="val">' + (full ? "▅▅▅▅▅▄▄▅▅▅" : "▅▅▅▅") + "</span>";
      if (full) h1 += " (16.6 GiB / 24.0 GiB)";
      lines.push('<span class="hdr">' + h1 + "</span>");

      if (S.mode === "search") {
        lines.push('<span class="val">Search: ' + esc(S.filter) + '<span class="cursor">▏</span></span>');
      }
      if (S.mode === "kill" && S.target) {
        lines = lines.concat(box(full
          ? ["Confirm " + S.signal, "PID: " + S.target.pid + "  User: " + S.target.user,
             "Command: " + S.target.cmd, "s/y/Enter confirms • Esc/n/other key cancels"]
          : ["Confirm " + S.signal, "PID: " + S.target.pid, "User: " + S.target.user,
             "Command: " + S.target.name, "s/y/Enter confirms", "Esc/n/other key cancels"],
          "warn", cap));
      }
      if (S.mode === "renice" && S.target) {
        var rl = ["Renice PID " + S.target.pid, "Current value: " + S.target.nice,
                  "New value [-20, 19]: " + S.niceInput + "▏"];
        if (S.dialogError) rl.push(S.dialogError);
        rl.push(full ? "Enter applies • Esc cancels" : "Enter applies");
        if (!full) rl.push("Esc cancels");
        lines = lines.concat(box(rl, "val", cap));
      }

      var header = full
        ? pad(head("PID", "pid"), 9, true) + " " + pad(head("USER", "user"), 11) +
          pad(head("CPU%", "cpu"), 7, true) + pad(head("MEM%", "mem"), 8, true) + " " + head("COMMAND", "name")
        : wide
          ? pad(head("PID", "pid"), 7, true) + " " + pad(head("USER", "user"), 10) +
            pad(head("CPU%", "cpu"), 7, true) + pad(head("MEM%", "mem"), 7, true) + " " + head("COMMAND", "name")
          : pad(head("PID", "pid"), 7, true) + pad(head("CPU%", "cpu"), 7, true) +
            pad(head("MEM%", "mem"), 7, true) + " " + head("COMMAND", "name");
      lines.push('<span class="hdr">' + header + "</span>");

      var show = Math.min(S.rows, list.length);
      for (var r = 0; r < show; r++) {
        var p = list[r];
        var row = full
          ? pad(p.pid, 8, true) + " " + pad(p.user, 11) + pad(p.cpu.toFixed(1), 6, true) +
            pad(p.mem.toFixed(1), 8, true) + " " + p.cmd
          : wide
            ? pad(p.pid, 6, true) + " " + pad(p.user, 10) + pad(p.cpu.toFixed(1), 6, true) +
              pad(p.mem.toFixed(1), 7, true) + " " + p.name
            : pad(p.pid, 6, true) + pad(p.cpu.toFixed(1), 7, true) +
              pad(p.mem.toFixed(1), 7, true) + " " + p.name;
        row = row.slice(0, cap - 1);
        lines.push(r === S.cursor
          ? '<span class="sel">&gt;' + esc(row) + "</span>"
          : " " + esc(row));
      }
      if (!list.length) {
        lines.push('<span class="foot">' +
          (S.filter ? "No processes match the filter." : "No processes found.") + "</span>");
      }

      var status = list.length + " processes";
      if (S.filter) {
        status = full
          ? list.length + " of " + S.procs.length + ' processes • filter: "' + S.filter + '"'
          : list.length + " of " + S.procs.length + ' • "' + S.filter + '"';
      }
      if (S.status) status = S.status;
      lines.push('<span class="foot">' + esc(status.slice(0, cap - 1)) + "</span>");

      if (cfg.footer !== false) {
        lines.push('<span class="foot wrapline">' + (full
          ? "↑ ↓/j navigate  •  k SIGTERM K SIGKILL r renice  •  c/m/p/n/u sort  •  / search  •  q quit"
          : "↑↓/j move • k/K signal • r renice • c/m/p/n/u sort • / search • q quit") + "</span>");
      }

      pre.innerHTML = lines.join("\n");
    }

    function sortBy(key) {
      if (S.key === key) S.desc = !S.desc;
      else { S.key = key; S.desc = (key === "cpu" || key === "mem"); }
      S.status = "";
    }

    function apply(signal) {
      var t = S.target;                    /* captured when the dialog opened */
      S.procs = S.procs.filter(function (p) { return p.pid !== t.pid; });
      S.status = "Sent " + signal + " to process " + t.pid + ".";
      S.pinned = false; S.mode = "normal"; S.target = null;
      if (cfg.onKill) cfg.onKill(t);
    }

    function send(k) {
      S.status = "";

      if (S.mode === "search") {
        if (k === "Escape") { S.filter = ""; S.mode = "normal"; }
        else if (k === "Enter") S.mode = "normal";
        else if (k === "Backspace") S.filter = S.filter.slice(0, -1);
        else if (k.length === 1) S.filter += k;      /* every key is literal */
        draw(); return;
      }
      if (S.mode === "kill") {
        if (k === "s" || k === "y" || k === "Enter") apply(S.signal);
        else { S.mode = "normal"; S.target = null; S.status = "Cancelled."; }
        draw(); return;
      }
      if (S.mode === "renice") {
        if (k === "Escape") { S.mode = "normal"; S.target = null; S.niceInput = ""; S.dialogError = ""; }
        else if (k === "Backspace") { S.niceInput = S.niceInput.slice(0, -1); S.dialogError = ""; }
        else if (k === "Enter") {
          var v = parseInt(S.niceInput, 10);
          if (S.niceInput === "" || isNaN(v) || v < -20 || v > 19) {
            S.dialogError = "Value out of range [-20, 19].";
          } else {
            S.target.nice = v;
            S.status = "Changed priority of " + S.target.pid + " to " + v + ".";
            S.mode = "normal"; S.target = null; S.niceInput = ""; S.dialogError = "";
          }
        } else if (/^[-0-9]$/.test(k)) { S.niceInput += k; S.dialogError = ""; }
        draw(); return;
      }

      var list = visible(), move = 0;
      if (k === "ArrowDown" || k === "j") move = 1;
      else if (k === "ArrowUp") move = -1;
      else if (k === "PageDown") move = 5;
      else if (k === "PageUp") move = -5;
      else if (k === "Home") { S.cursor = 0; S.pinned = true; }
      else if (k === "End") { S.cursor = list.length - 1; S.pinned = true; }
      else if (k === "c") sortBy("cpu");
      else if (k === "m") sortBy("mem");
      else if (k === "p") sortBy("pid");
      else if (k === "n") sortBy("name");
      else if (k === "u") sortBy("user");
      else if (k === "/") S.mode = "search";
      else if ((k === "k" || k === "K") && list.length) {
        S.target = list[Math.min(S.cursor, list.length - 1)];
        S.signal = k === "K" ? "SIGKILL" : "SIGTERM";
        S.mode = "kill";
      } else if (k === "r" && list.length) {
        S.target = list[Math.min(S.cursor, list.length - 1)];
        S.niceInput = ""; S.dialogError = ""; S.mode = "renice";
      } else if (k === "q") {
        S.status = "q quits the real program. This one stays.";
      }

      if (move) {
        S.pinned = true;
        S.cursor = clamp(S.cursor + move, 0, Math.max(0, list.length - 1));
      }
      if (S.pinned) {
        var l2 = visible();
        if (l2.length) { S.cursor = clamp(S.cursor, 0, l2.length - 1); S.selectedPid = l2[S.cursor].pid; }
      }
      draw();
    }

    /* Values drift the way a real machine's do, so the tables never look posed. */
    function tick() {
      for (var i = 0; i < S.procs.length; i++) {
        var p = S.procs[i];
        p.cpu = clamp(p.cpu + (Math.random() - 0.48) * 5, 0.1, 46);
        p.mem = clamp(p.mem + (Math.random() - 0.5) * 0.2, 0.1, 9);
      }
      S.hist.push(Math.min(99, S.procs.reduce(function (a, p) { return a + p.cpu; }, 0) / 1.9));
      if (S.hist.length > 10) S.hist.shift();
      draw();
    }

    if (cfg.clickHeader) {
      screen.addEventListener("click", function (e) {
        var b = e.target.closest(".colbtn");
        if (b) { sortBy(b.getAttribute("data-col")); draw(); }
      });
      screen.addEventListener("keydown", function (e) {
        var b = e.target.closest(".colbtn");
        if (b && (e.key === "Enter" || e.key === " ")) {
          e.preventDefault(); sortBy(b.getAttribute("data-col")); draw();
        }
      });
    }

    draw();
    window.addEventListener("resize", draw);

    var timer = null;
    if (!reduced && cfg.live !== false && "IntersectionObserver" in window) {
      new IntersectionObserver(function (en) {
        if (en[0].isIntersecting && !timer) timer = setInterval(tick, 1000);
        else if (!en[0].isIntersecting && timer) { clearInterval(timer); timer = null; }
      }, { threshold: 0.04 }).observe(screen);
    }

    return {
      S: S, draw: draw, send: send, visible: visible,
      pause: function () { if (timer) { clearInterval(timer); timer = null; } },
      tick: tick
    };
  }

  /* ---- small helpers for building controls ---- */

  function controls(after) {
    var el = document.createElement("div");
    el.className = "controls";
    after.parentNode.insertBefore(el, after.nextSibling);
    return el;
  }
  function chip(parent, label, hint, cls) {
    var b = document.createElement("button");
    b.type = "button";
    b.className = "chip" + (cls ? " " + cls : "");
    b.innerHTML = esc(label) + (hint ? "<small>" + esc(hint) + "</small>" : "");
    parent.appendChild(b);
    return b;
  }
  function label(parent, text) {
    var s = document.createElement("span");
    s.className = "lbl";
    s.textContent = text;
    parent.appendChild(s);
    return s;
  }
  function verdict(after) {
    var el = document.createElement("p");
    el.className = "verdict";
    el.setAttribute("role", "status");
    after.parentNode.insertBefore(el, after.nextSibling);
    return el;
  }

  /* ================= the hero terminal ===================================== */

  var play = document.getElementById("play");
  var hint = document.getElementById("playHint");
  var hero = Term(document.getElementById("heroScreen"), { clickHeader: true });

  play.addEventListener("keydown", function (e) {
    if (e.key === "Tab") return;
    e.preventDefault();
    hero.send(e.key);
  });
  play.addEventListener("focus", function () {
    play.classList.add("live");
    hint.innerHTML = '<span class="on">Listening — try c, m, /, k, r</span>';
  });
  play.addEventListener("blur", function () {
    play.classList.remove("live");
    hint.innerHTML = "<span>Click the table, then use the real keys</span>";
  });
  document.getElementById("chips").addEventListener("click", function (e) {
    var b = e.target.closest(".chip");
    if (!b) return;
    play.focus();
    hero.send(b.getAttribute("data-key"));
  });

  /* ================= one demo per section ================================== */

  function demo(name) { return document.querySelector('[data-demo="' + name + '"]'); }

  /* --- sorting: press a column, press it again to reverse ---------------- */
  (function () {
    var el = demo("sort");
    if (!el) return;
    var t = Term(el, { rows: 6, footer: false, clickHeader: true });
    var c = controls(el);
    label(c, "Sort by");
    [["c", "cpu"], ["m", "mem"], ["p", "pid"], ["n", "name"], ["u", "user"]].forEach(function (k) {
      chip(c, k[0], k[1]).addEventListener("click", function () { t.send(k[0]); });
    });
    var v = verdict(c);
    v.innerHTML = "The column header carries the arrow. Press the same key again to reverse it — and watch the ties: equal values always fall back to PID ascending, so rows never shuffle on their own.";
  })();

  /* --- search: type, and watch the count ---------------------------------- */
  (function () {
    var el = demo("search");
    if (!el) return;
    var t = Term(el, { rows: 6, footer: false });
    var c = controls(el);
    label(c, "Filter");
    var input = document.createElement("input");
    input.type = "text";
    input.placeholder = "zen, root, python…";
    input.setAttribute("aria-label", "Filter the process list");
    c.appendChild(input);
    input.addEventListener("input", function () {
      t.S.filter = input.value;
      t.S.pinned = false;
      t.draw();
    });
    [["zen", "app"], ["root", "user"], ["xyz", "no match"]].forEach(function (x) {
      chip(c, x[0], x[1]).addEventListener("click", function () {
        input.value = x[0];
        input.dispatchEvent(new Event("input"));
      });
    });
    var v = verdict(c);
    v.innerHTML = "It matches the name, the full command and the owner, case-insensitively. The refresh keeps running underneath — a filtered view is still a live view.";
  })();

  /* --- signals: prove the target cannot drift ----------------------------- */
  (function () {
    var el = demo("signals");
    if (!el) return;
    var t = Term(el, { rows: 5, footer: false, live: false });
    var c = controls(el);
    var v = verdict(c);

    var open = chip(c, "k", "open SIGTERM", "hot");
    var shuffle = chip(c, "↻", "let it refresh");
    var confirm = chip(c, "Enter", "confirm", "hot");
    var cancel = chip(c, "Esc", "cancel");
    var reset = chip(c, "↺", "reset");

    var aimed = null;
    function sync() {
      var dialog = t.S.mode === "kill";
      shuffle.disabled = !dialog;
      confirm.disabled = !dialog;
      cancel.disabled = !dialog;
      open.disabled = dialog;
      [shuffle, confirm, cancel, open].forEach(function (b) {
        b.style.opacity = b.disabled ? "0.4" : "1";
        b.style.cursor = b.disabled ? "default" : "pointer";
      });
    }
    function say(text, cls) {
      v.className = "verdict" + (cls ? " " + cls : "");
      v.innerHTML = text;
    }

    open.addEventListener("click", function () {
      t.send("k");
      aimed = t.S.target;
      say("Aimed at <b>PID " + aimed.pid + "</b> — " + esc(aimed.name) +
          ". Now let the list refresh underneath the dialog.");
      sync();
    });
    shuffle.addEventListener("click", function () {
      t.tick();
      var top = t.visible()[0];
      say("The list reordered: <b>PID " + top.pid + "</b> is now the top row. " +
          "The dialog is still aimed at <b>PID " + aimed.pid + "</b>. Confirm and see which one goes.");
      sync();
    });
    confirm.addEventListener("click", function () {
      var gone = aimed;
      t.send("Enter");
      var survived = t.S.procs.some(function (p) { return p.pid === gone.pid; });
      say(survived
        ? "The signal went somewhere else. That would be the bug."
        : "Killed <b>PID " + gone.pid + "</b> — the process you aimed at, not the one that moved into that row.",
        survived ? "bad" : "good");
      sync();
    });
    cancel.addEventListener("click", function () {
      t.send("Escape");
      say("Cancelled. Nothing was sent.");
      sync();
    });
    reset.addEventListener("click", function () {
      t.S.procs = seedProcs();
      t.S.mode = "normal"; t.S.target = null; t.S.status = ""; t.S.pinned = false;
      t.draw(); aimed = null;
      say("Back to twelve processes.");
      sync();
    });

    say("Open the confirmation, shuffle the list under it, then confirm. The PID is captured when the dialog opens.");
    sync();
  })();

  /* --- renice: the range is enforced before the OS is asked --------------- */
  (function () {
    var el = demo("renice");
    if (!el) return;
    var t = Term(el, { rows: 4, footer: false, live: false });
    var c = controls(el);
    label(c, "New value");
    var range = document.createElement("input");
    range.type = "range"; range.min = "-20"; range.max = "19"; range.value = "5";
    range.setAttribute("aria-label", "New nice value");
    c.appendChild(range);
    var out2 = document.createElement("span");
    out2.className = "lbl";
    c.appendChild(out2);

    var v = verdict(c);
    function openDialog(value) {
      if (t.S.mode !== "renice") t.send("r");
      t.S.niceInput = String(value);
      t.S.dialogError = "";
      t.draw();
    }
    function show(value) {
      out2.textContent = value;
      openDialog(value);
      v.className = "verdict";
      v.innerHTML = value < 0
        ? "Below zero the process asks for <b>more</b> CPU than its neighbours. On a real machine that usually needs privileges, even on your own process."
        : value === 0
          ? "Zero is where everything starts."
          : "Above zero the process yields more readily. You can always do this to your own processes.";
    }
    range.addEventListener("input", function () { show(parseInt(range.value, 10)); });
    chip(c, "Enter", "apply").addEventListener("click", function () {
      t.send("Enter");
      v.className = "verdict good";
      v.innerHTML = esc(t.S.status || "Applied.");
    });
    chip(c, "99", "out of range").addEventListener("click", function () {
      openDialog(99);
      t.send("Enter");
      v.className = "verdict bad";
      v.innerHTML = "Rejected in the dialog. The system call is never made with a value it would refuse.";
    });
    show(5);
  })();

  /* --- sparklines: why the scale is fixed --------------------------------- */
  (function () {
    var el = demo("spark");
    if (!el) return;
    var pre = document.createElement("pre");
    el.textContent = "";
    el.appendChild(pre);

    var buf = [];
    var load = 6;
    function push(v) { buf.push(v); if (buf.length > 24) buf.shift(); }
    for (var i = 0; i < 24; i++) push(load);

    function normalised(hist, width) {
      var max = Math.max.apply(null, hist) || 1;
      var out = "";
      for (var j = Math.max(0, hist.length - width); j < hist.length; j++) {
        out += block((hist[j] / max) * 100);
      }
      return out;
    }
    function render() {
      var w = window.innerWidth < 620 ? 12 : 24;
      pre.innerHTML =
        '<span class="hdr">load          </span>' + pad(load.toFixed(0), 3, true) + "%\n" +
        '<span class="hdr">fixed 0..100  </span><span class="val">' + spark(buf, w) + "</span>\n" +
        '<span class="hdr">self-scaled   </span><span class="warn">' + normalised(buf, w) + "</span>";
    }
    var c = controls(el);
    label(c, "Load");
    var range = document.createElement("input");
    range.type = "range"; range.min = "0"; range.max = "100"; range.value = "6";
    range.setAttribute("aria-label", "Machine load");
    c.appendChild(range);
    range.addEventListener("input", function () { load = +range.value; });

    var v = verdict(c);
    v.innerHTML = "Drag it down to a few percent. The fixed scale goes flat, which is the truth. The self-scaling one still shows a busy graph on an idle machine — which is why pmon does not use it.";

    render();
    if (!reduced) {
      new IntersectionObserver(function (en) {
        if (!en[0].isIntersecting) return;
      }, {}).observe(el);
      setInterval(function () {
        push(clamp(load + (Math.random() - 0.5) * 6, 0, 100));
        render();
      }, 700);
    }
  })();

  /* --- delta vs cumulative: the number everyone doubts --------------------- */
  (function () {
    var el = demo("delta");
    if (!el) return;
    var pre = document.createElement("pre");
    el.appendChild(pre);

    var t0 = 0, busyUntil = 6, total = 0, prev = 0, deltaHist = [], cumHist = [];
    function reset() {
      t0 = 0; total = 0; prev = 0; deltaHist = []; cumHist = [];
    }
    function step() {
      t0 += 1;
      var burning = t0 <= busyUntil;
      var used = burning ? 0.85 : 0.01;      /* seconds of CPU in this second */
      total += used;
      var delta = (total - prev) * 100;
      prev = total;
      var cum = (total / t0) * 100;
      deltaHist.push(delta); cumHist.push(cum);
      if (deltaHist.length > 26) { deltaHist.shift(); cumHist.shift(); }
      render(burning);
      if (t0 > 26) reset();
    }
    function render(burning) {
      var d = deltaHist[deltaHist.length - 1] || 0;
      var c2 = cumHist[cumHist.length - 1] || 0;
      var narrow = window.innerWidth < 620;
      var w = narrow ? 10 : 20;
      pre.innerHTML =
        '<span class="hdr">' + (narrow ? "burned a core for 6s, then stopped"
                                       : "a process that burned a core for six seconds, then stopped") + "</span>\n" +
        '<span class="hdr">' + pad("state", narrow ? 12 : 24) + "</span>" +
        (burning ? '<span class="warn">busy</span>' : '<span class="foot">idle</span>') + "\n" +
        '<span class="hdr">' + pad(narrow ? "delta" : "delta (what pmon shows)", narrow ? 12 : 24) +
        '</span><span class="val">' + pad(d.toFixed(1), 5, true) + "% " + spark(deltaHist, w) + "</span>\n" +
        '<span class="hdr">' + pad(narrow ? "cumulative" : "cumulative average", narrow ? 12 : 24) +
        '</span><span class="warn">' + pad(c2.toFixed(1), 5, true) + "% " + spark(cumHist, w) + "</span>";
    }
    var c = controls(el);
    chip(c, "↺", "run again").addEventListener("click", function () { reset(); step(); });
    var v = verdict(c);
    v.innerHTML = "Once the process goes idle the delta drops to zero, which is what you want to see. The cumulative average keeps reporting a busy process long after it stopped — that is the number htop-style tools inherit from the kernel, and the reason pmon computes its own.";
    step();
    if (!reduced) setInterval(step, 900);
  })();

  /* ================= footer : the page as a process table ==================
     Built from the sections themselves, so the index cannot drift from the
     page it indexes. */

  (function () {
    var host = document.getElementById("siteIndex");
    if (!host) return;

    var rows = [];
    document.querySelectorAll(".col-label[data-blurb]").forEach(function (lab) {
      var band = lab.closest(".band");
      if (!band || band.tagName === "FOOTER") return;
      var idx = lab.querySelector(".idx");
      var pid = idx ? (idx.textContent.match(/\d+/) || [""])[0] : "";
      var name = (lab.childNodes[lab.childNodes.length - 1].textContent || "").trim();
      if (!band.id) band.id = "sec-" + name.toLowerCase();
      rows.push({ pid: pid, name: name, blurb: lab.getAttribute("data-blurb"), id: band.id });
    });
    if (!rows.length) return;

    var narrow = function () { return host.clientWidth < 420; };

    function render() {
      var small = narrow();
      var out = ['<span class="hdr headrow">' + pad("PID", 7, true) + " " +
        pad("SECTION", small ? 12 : 13) + (small ? "" : "WHAT IS THERE") + "</span>"];
      rows.forEach(function (r) {
        var line = '<span class="pid">' + pad(r.pid, 7, true) + "</span> " +
          esc(pad(r.name, small ? 12 : 13)) +
          (small ? "" : '<span class="blurb">' + esc(r.blurb) + "</span>");
        out.push('<a href="#' + r.id + '">' + line + "</a>");
      });
      host.innerHTML = "<pre>" + out.join("") + "</pre>";
    }
    render();
    window.addEventListener("resize", render);

    /* Smooth, but only for people who asked for motion. */
    host.addEventListener("click", function (e) {
      var a = e.target.closest("a");
      if (!a) return;
      var target = document.querySelector(a.getAttribute("href"));
      if (!target) return;
      e.preventDefault();
      target.scrollIntoView({ behavior: reduced ? "auto" : "smooth", block: "start" });
      history.replaceState(null, "", a.getAttribute("href"));
    });

    var top = document.getElementById("toTop");
    if (top) {
      top.addEventListener("click", function (e) {
        e.preventDefault();
        window.scrollTo({ top: 0, behavior: reduced ? "auto" : "smooth" });
      });
    }

    var copy = document.getElementById("copyRun");
    var cmd = document.getElementById("runCmd");
    if (copy && cmd) {
      copy.addEventListener("click", function () {
        var text = cmd.textContent;
        var done = function () {
          copy.textContent = "copied";
          setTimeout(function () { copy.textContent = "copy"; }, 1600);
        };
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(text).then(done, function () { copy.textContent = "press ⌘C"; });
        } else {
          var sel = window.getSelection();
          var range = document.createRange();
          range.selectNodeContents(cmd);
          sel.removeAllRanges(); sel.addRange(range);
          copy.textContent = "press ⌘C";
        }
      });
    }
  })();

  /* ================= the process field (three.js) =========================== */

  var field = document.getElementById("field");
  var readout = document.getElementById("fieldReadout");

  function startField() {
    if (typeof THREE === "undefined" || !field) return;

    /* A phone gets a smaller field and a cheaper buffer: same picture, less work. */
    var small = window.innerWidth < 620;
    var COLSN = small ? 16 : 30, ROWS = small ? 8 : 12, N = COLSN * ROWS;
    var renderer;
    try {
      renderer = new THREE.WebGLRenderer({
        canvas: field, antialias: !small, alpha: true, powerPreference: "low-power"
      });
    } catch (err) { return; }
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, small ? 1.2 : 1.6));

    var scene = new THREE.Scene();
    var camera = new THREE.PerspectiveCamera(42, 1, 0.1, 400);

    var geo = new THREE.BoxGeometry(1, 1, 1);
    var mat = new THREE.MeshBasicMaterial({ transparent: true, opacity: 0.2, depthWrite: false });
    var mesh = new THREE.InstancedMesh(geo, mat, N);
    mesh.frustumCulled = false;
    scene.add(mesh);

    /* One entry per process on an imaginary machine. */
    var items = [];
    for (var i = 0; i < N; i++) {
      var heavy = Math.random() < 0.12;
      items.push({
        pid: 100 + Math.floor(Math.random() * 90000),
        cpu: heavy ? 0.35 + Math.random() * 0.65 : Math.random() * Math.random() * 0.22,
        mem: Math.random() * Math.random(),
        keep: Math.random() < 0.18,     /* would survive a filter              */
        h: 0.02, tH: 0.02,
        x: 0, z: 0, tx: 0, tz: 0,
        c: new THREE.Color(), tc: new THREE.Color(),
        dead: 0
      });
    }
    var byCpu = items.slice().sort(function (a, b) { return b.cpu - a.cpu; });
    var byMem = items.slice().sort(function (a, b) { return b.mem - a.mem; });

    var SX = small ? 2.4 : 1.5, SZ = small ? 2.4 : 1.5;
    function cell(rank, obj) {
      var col = rank % COLSN, row = Math.floor(rank / COLSN);
      obj.tx = (col - (COLSN - 1) / 2) * SX;
      obj.tz = (row - (ROWS - 1) / 2) * SZ;
    }

    var palette = { ink: new THREE.Color(), live: new THREE.Color(), danger: new THREE.Color() };
    function readPalette() {
      palette.ink.set(token("--ink") || "#12151A");
      palette.live.set(token("--live") || "#0A6E6E");
      palette.danger.set(token("--danger") || "#A32B1E");
      renderer.setClearColor(0x000000, 0);
    }
    readPalette();

    var dummy = new THREE.Object3D();
    var killIndex = -1, killT = 0;

    /* Each band of the page puts the field into a different state. The states
       are the ones the page is describing at that point. */
    function layout() {
      var name = (marks[section] && marks[section].name || "").toLowerCase();
      var sorted = name !== "start";
      var order = name === "sort" ? byMem : byCpu;
      var filtering = name === "search";
      var killing = name === "signals";
      var priority = name === "priority";

      if (killing && killIndex < 0) killIndex = items.indexOf(byCpu[0]);
      if (!killing) { killIndex = -1; killT = 0; }

      for (var i = 0; i < N; i++) {
        var it = items[i];
        var rank = sorted ? order.indexOf(it) : i;
        cell(rank, it);

        var h = 0.06 + it.cpu * 5.2;
        var col = palette.ink;
        var dim = 1;

        if (filtering && !it.keep) { h = 0.05; dim = 0.25; }
        if (priority) {
          col = it.cpu > 0.5 ? palette.danger : palette.live;
          h = 0.06 + (0.25 + it.mem * 0.75) * 4.2;
        } else if (it.cpu > 0.72) {
          col = palette.live;
        }
        if (i === killIndex) {
          col = palette.danger;
          h = h * (1 - killT);
        }

        it.tH = h;
        it.tc.copy(col).lerp(palette.ink, 0);
        it.dim = dim;
      }
    }

    function frame(dt) {
      layout();
      if (killIndex >= 0) killT = Math.min(1, killT + dt * 0.9);

      for (var i = 0; i < N; i++) {
        var it = items[i];
        var s = reduced ? 1 : 1 - Math.pow(0.001, dt);
        it.h = lerp(it.h, it.tH, s);
        it.x = lerp(it.x, it.tx, s);
        it.z = lerp(it.z, it.tz, s);
        it.c.lerp(it.tc, s);

        dummy.position.set(it.x, it.h / 2, it.z);
        dummy.scale.set(0.4, Math.max(it.h, 0.02), 0.4);
        dummy.updateMatrix();
        mesh.setMatrixAt(i, dummy.matrix);
        mesh.setColorAt(i, it.c);
      }
      mesh.instanceMatrix.needsUpdate = true;
      if (mesh.instanceColor) mesh.instanceColor.needsUpdate = true;

      /* The camera descends from a plan view into the skyline as you read. */
      var p = progress;
      var ang = -0.5 + p * 1.2 + pointer.x * 0.25;
      var dist = lerp(30, 20, Math.sin(p * Math.PI));
      var hgt = lerp(21, 6.5, p) + pointer.y * 2.2;
      camera.position.set(Math.sin(ang) * dist, hgt, Math.cos(ang) * dist);
      camera.lookAt(0, lerp(0, 2.2, p), 0);

      mesh.material.opacity = lerp(0.16, 0.42, clamp(p * 1.8, 0, 1));
      renderer.render(scene, camera);
    }

    function resize() {
      var w = window.innerWidth, h = window.innerHeight;
      renderer.setSize(w, h, false);
      camera.aspect = w / h;
      camera.updateProjectionMatrix();
    }
    resize();
    window.addEventListener("resize", resize);

    var pointer = { x: 0, y: 0, px: 0, py: 0, active: false };
    window.addEventListener("pointermove", function (e) {
      pointer.x = (e.clientX / window.innerWidth) * 2 - 1;
      pointer.y = -((e.clientY / window.innerHeight) * 2 - 1);
      pointer.px = e.clientX; pointer.py = e.clientY;
      pointer.active = true;
    }, { passive: true });

    /* Naming what the cursor is over turns the field from wallpaper into data. */
    var ray = new THREE.Raycaster();
    var lastPick = 0;
    function pick(now) {
      if (small || !pointer.active || now - lastPick < 90) return;
      lastPick = now;
      ray.setFromCamera({ x: pointer.x, y: pointer.y }, camera);
      var hit = ray.intersectObject(mesh, false)[0];
      if (hit && hit.instanceId != null) {
        var it = items[hit.instanceId];
        readout.textContent = "PID " + it.pid + "   " + (it.cpu * 100).toFixed(1) + "%";
        readout.style.left = Math.min(pointer.px + 16, window.innerWidth - 150) + "px";
        readout.style.top = (pointer.py + 16) + "px";
        readout.classList.add("on");
      } else {
        readout.classList.remove("on");
      }
    }

    var last = performance.now();
    function loop(now) {
      var dt = Math.min((now - last) / 1000, 0.05);
      last = now;
      frame(dt);
      pick(now);
      requestAnimationFrame(loop);
    }

    if (reduced) {
      frame(1);
    } else {
      requestAnimationFrame(loop);
    }

    var mo = new MutationObserver(readPalette);
    mo.observe(document.documentElement, { attributes: true, attributeFilter: ["data-theme"] });
    window.matchMedia("(prefers-color-scheme: dark)").addEventListener("change", readPalette);
  }

  /* ================= scroll wiring ========================================= */

  var ticking = false;
  function onScroll() {
    if (ticking) return;
    ticking = true;
    requestAnimationFrame(function () {
      readScroll();
      paintBar();
      ticking = false;
    });
  }
  window.addEventListener("scroll", onScroll, { passive: true });
  window.addEventListener("resize", function () { measure(); readScroll(); paintBar(); });
  window.addEventListener("load", function () { measure(); readScroll(); paintBar(); });

  measure(); readScroll(); paintBar();

  /* ================= reveals =============================================== */

  var bands = document.querySelectorAll(".band");
  for (var b = 1; b < bands.length; b++) bands[b].classList.add("reveal");
  if (!reduced && "IntersectionObserver" in window) {
    var ro = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) {
        if (en.isIntersecting) { en.target.classList.add("in"); ro.unobserve(en.target); }
      });
    }, { rootMargin: "0px 0px -12% 0px" });
    for (var c = 1; c < bands.length; c++) ro.observe(bands[c]);
  } else {
    for (var d = 0; d < bands.length; d++) bands[d].classList.add("in");
  }

  startField();
})();
