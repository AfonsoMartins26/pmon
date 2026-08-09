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

  /* ================= the program, as a component ===========================
     One terminal engine. The hero runs it under your keys; the tutorial runs
     it under the scroll. Both render exactly what the program renders. */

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
    var pre = screen.querySelector("pre") || screen.appendChild(document.createElement("pre"));

    var S = {
      procs: seedProcs(),
      key: "cpu", desc: true, filter: "", mode: "normal",
      cursor: 0, selectedPid: 0, pinned: false,
      target: null, signal: "", niceInput: "", dialogError: "",
      status: "", hist: [4, 6, 5, 9, 7, 12, 10, 14, 11, 13],
      rows: cfg.rows || 7,
      shell: null,        /* when set, we are at a prompt, not in the program */
      zeroed: false       /* the opening snapshot, before any delta exists    */
    };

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
        if (k === "cpu") o = (S.zeroed ? 0 : a.cpu - b.cpu);
        else if (k === "mem") o = a.mem - b.mem;
        else if (k === "pid") o = a.pid - b.pid;
        else if (k === "name") o = a.name.localeCompare(b.name);
        else if (k === "user") o = a.user.localeCompare(b.user);
        if (o !== 0) return desc ? -o : o;
        return a.pid - b.pid;     /* stable tiebreak, as the program does */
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

    function boxLines(lines, cls, width) {
      var w = Math.max(18, Math.min(width - 2, 54));
      var o = ['<span class="' + cls + '">╭' + "─".repeat(w) + "╮</span>"];
      lines.forEach(function (l) {
        o.push('<span class="' + cls + '">│ ' + pad(l.slice(0, w - 2), w - 1) + "│</span>");
      });
      o.push('<span class="' + cls + '">╰' + "─".repeat(w) + "╯</span>");
      return o;
    }

    function draw() {
      if (S.shell) { pre.innerHTML = S.shell.join("\n"); return; }

      var list = visible();
      reselect(list);
      var cap = capacity();
      var full = cap >= 84, wide = cap >= 52;

      var sys = 0;
      for (var i = 0; i < S.procs.length; i++) sys += S.procs[i].cpu;
      sys = S.zeroed ? 0 : Math.min(99, sys / 1.9);

      var arrow = S.desc ? "↓" : "↑";
      function head(label) { return label === COLS[S.key] ? label + " " + arrow : label + "  "; }

      var lines = [];
      var h1 = "CPU " + pad(sys.toFixed(1), 5, true) + "% " +
        '<span class="val">' + spark(S.zeroed ? [0] : S.hist, full ? 10 : 4) + "</span>" +
        "  MEM  69.2% " + '<span class="val">' + (full ? "▅▅▅▅▅▄▄▅▅▅" : "▅▅▅▅") + "</span>";
      if (full) h1 += " (16.6 GiB / 24.0 GiB)";
      lines.push('<span class="hdr">' + h1 + "</span>");

      if (S.mode === "search") {
        lines.push('<span class="val">Search: ' + esc(S.filter) + '<span class="cursor">▏</span></span>');
      }
      if (S.mode === "kill" && S.target) {
        lines = lines.concat(boxLines(full
          ? ["Confirm " + S.signal, "PID: " + S.target.pid + "  User: " + S.target.user,
             "Command: " + S.target.cmd, "s/y/Enter confirms • Esc/n/other key cancels"]
          : ["Confirm " + S.signal, "PID: " + S.target.pid, "User: " + S.target.user,
             "Command: " + S.target.name, "s/y/Enter confirms", "Esc/n/other cancels"],
          "warn", cap));
      }
      if (S.mode === "renice" && S.target) {
        var rl = ["Renice PID " + S.target.pid, "Current value: " + S.target.nice,
                  "New value [-20, 19]: " + S.niceInput + "▏"];
        if (S.dialogError) rl.push(S.dialogError);
        rl.push(full ? "Enter applies • Esc cancels" : "Enter applies");
        if (!full) rl.push("Esc cancels");
        lines = lines.concat(boxLines(rl, "val", cap));
      }

      var header = full
        ? pad(head("PID"), 9, true) + " " + pad(head("USER"), 11) + pad(head("CPU%"), 7, true) +
          pad(head("MEM%"), 8, true) + " " + head("COMMAND")
        : wide
          ? pad(head("PID"), 7, true) + " " + pad(head("USER"), 10) + pad(head("CPU%"), 7, true) +
            pad(head("MEM%"), 7, true) + " " + head("COMMAND")
          : pad(head("PID"), 7, true) + pad(head("CPU%"), 7, true) + pad(head("MEM%"), 7, true) +
            " " + head("COMMAND");
      lines.push('<span class="hdr">' + header + "</span>");

      var show = Math.min(S.rows, list.length);
      for (var r = 0; r < show; r++) {
        var p = list[r];
        var cpu = S.zeroed ? 0 : p.cpu;
        var row = full
          ? pad(p.pid, 8, true) + " " + pad(p.user, 11) + pad(cpu.toFixed(1), 6, true) +
            pad(p.mem.toFixed(1), 8, true) + " " + p.cmd
          : wide
            ? pad(p.pid, 6, true) + " " + pad(p.user, 10) + pad(cpu.toFixed(1), 6, true) +
              pad(p.mem.toFixed(1), 7, true) + " " + p.name
            : pad(p.pid, 6, true) + pad(cpu.toFixed(1), 7, true) +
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
      lines.push('<span class="foot wrapline">' + (full
        ? "↑ ↓/j navigate  •  k SIGTERM K SIGKILL r renice  •  c/m/p/n/u sort  •  / search  •  q quit"
        : "↑↓/j move • k/K signal • r renice • c/m/p/n/u sort • / search • q quit") + "</span>");

      pre.innerHTML = lines.join("\n");
    }

    function sortBy(key) {
      if (S.key === key) S.desc = !S.desc;
      else { S.key = key; S.desc = (key === "cpu" || key === "mem"); }
      S.status = "";
    }

    function send(k) {
      if (S.shell) return;
      S.status = "";

      if (S.mode === "search") {
        if (k === "Escape") { S.filter = ""; S.mode = "normal"; }
        else if (k === "Enter") S.mode = "normal";
        else if (k === "Backspace") S.filter = S.filter.slice(0, -1);
        else if (k.length === 1) S.filter += k;     /* every key is literal */
        draw(); return;
      }
      if (S.mode === "kill") {
        if (k === "s" || k === "y" || k === "Enter") {
          var t = S.target;                  /* captured when the dialog opened */
          S.procs = S.procs.filter(function (p) { return p.pid !== t.pid; });
          S.status = "Sent " + S.signal + " to process " + t.pid + ".";
          S.pinned = false; S.mode = "normal"; S.target = null;
        } else { S.mode = "normal"; S.target = null; S.status = "Cancelled."; }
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

    /* Values drift the way a real machine's do, so no table ever looks posed. */
    function tick() {
      if (S.shell || S.zeroed) return;
      for (var i = 0; i < S.procs.length; i++) {
        var p = S.procs[i];
        p.cpu = clamp(p.cpu + (Math.random() - 0.48) * 5, 0.1, 46);
        p.mem = clamp(p.mem + (Math.random() - 0.5) * 0.2, 0.1, 9);
      }
      S.hist.push(Math.min(99, S.procs.reduce(function (a, p) { return a + p.cpu; }, 0) / 1.9));
      if (S.hist.length > 10) S.hist.shift();
      draw();
    }

    function reset() {
      S.procs = seedProcs();
      S.key = "cpu"; S.desc = true; S.filter = ""; S.mode = "normal";
      S.cursor = 0; S.selectedPid = 0; S.pinned = false;
      S.target = null; S.niceInput = ""; S.dialogError = "";
      S.status = ""; S.shell = null; S.zeroed = false;
    }

    draw();
    window.addEventListener("resize", draw);

    var timer = null;
    if (!reduced && cfg.live !== false && "IntersectionObserver" in window) {
      new IntersectionObserver(function (en) {
        if (en[0].isIntersecting && !timer) timer = setInterval(tick, 1000);
        else if (!en[0].isIntersecting && timer) { clearInterval(timer); timer = null; }
      }, { threshold: 0.05 }).observe(screen);
    }

    return { S: S, draw: draw, send: send, tick: tick, reset: reset, visible: visible };
  }

  /* ================= hero : you drive it =================================== */

  var play = document.getElementById("play");
  var hint = document.getElementById("playHint");
  var hero = Term(document.getElementById("heroScreen"), { rows: 6 });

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
    hint.textContent = "Click the table and use the real keys";
  });
  document.getElementById("chips").addEventListener("click", function (e) {
    var b = e.target.closest(".cap");
    if (!b) return;
    play.focus();
    hero.send(b.getAttribute("data-key"));
  });

  /* ================= tutorial : the scroll drives the terminal ==============
     Each step sets the terminal's whole state rather than nudging it, so
     scrolling backwards lands you exactly where you were. */

  var tut = Term(document.getElementById("tutScreen"), { rows: 6, live: false });
  var tutTitle = document.getElementById("tutTitle");
  var tutStep = document.getElementById("tutStep");
  var tutName = document.getElementById("tutName");
  var tutBar = document.getElementById("tutBar");
  var stepEls = [].slice.call(document.querySelectorAll(".step"));

  var typing = null;
  function typeInto(prefix, text, after) {
    if (typing) { clearInterval(typing); typing = null; }
    if (reduced) {
      tut.S.shell = prefix.concat(['<span class="prompt">$</span> ' + esc(text)]);
      tut.draw();
      if (after) after();
      return;
    }
    var i = 0;
    typing = setInterval(function () {
      i++;
      tut.S.shell = prefix.concat(['<span class="prompt">$</span> ' + esc(text.slice(0, i)) +
        '<span class="cursor"> </span>']);
      tut.draw();
      if (i >= text.length) {
        clearInterval(typing); typing = null;
        setTimeout(function () {
          tut.S.shell = prefix.concat(['<span class="prompt">$</span> ' + esc(text)]);
          tut.draw();
          if (after) after();
        }, 420);
      }
    }, 34);
  }

  var pinnedTimer = null;
  function stopTimers() {
    if (typing) { clearInterval(typing); typing = null; }
    if (pinnedTimer) { clearInterval(pinnedTimer); pinnedTimer = null; }
  }

  var ACTIONS = {
    build: function () {
      tut.reset();
      typeInto([], "go build -o pmon ./cmd/pmon", function () {
        tut.S.shell = ['<span class="prompt">$</span> go build -o pmon ./cmd/pmon',
                       '<span class="foot">(no output — it worked)</span>'];
        tut.draw();
      });
      return "zsh";
    },
    run: function () {
      tut.reset();
      typeInto([], "./pmon", function () {
        tut.S.shell = null;
        tut.S.zeroed = true;      /* the opening frame has no delta to show */
        tut.S.status = "";
        tut.draw();
      });
      return "zsh";
    },
    read: function () { tut.reset(); tut.draw(); return "pmon"; },
    sort: function () {
      tut.reset();
      tut.send("m");
      return "pmon";
    },
    search: function () {
      tut.reset();
      tut.send("/");
      if (reduced) { "zen".split("").forEach(tut.send); return "pmon"; }
      var letters = "zen".split(""), i = 0;
      typing = setInterval(function () {
        tut.send(letters[i++]);
        if (i >= letters.length) { clearInterval(typing); typing = null; }
      }, 260);
      return "pmon";
    },
    select: function () {
      tut.reset();
      tut.send("ArrowDown"); tut.send("ArrowDown");
      return "pmon";
    },
    kill: function () {
      tut.reset();
      tut.send("k");
      return "pmon";
    },
    pinned: function () {
      tut.reset();
      tut.send("k");
      if (reduced) { tut.tick(); return "pmon"; }
      pinnedTimer = setInterval(function () { tut.tick(); }, 900);
      return "pmon";
    },
    confirm: function () {
      tut.reset();
      tut.send("k");
      setTimeout(function () { tut.send("Enter"); }, reduced ? 0 : 700);
      return "pmon";
    },
    renice: function () {
      /* The dialog stays open: this step is about the range, not the apply. */
      tut.reset();
      tut.send("r");
      if (reduced) { tut.send("5"); return "pmon"; }
      setTimeout(function () { tut.send("5"); }, 650);
      return "pmon";
    },
    quit: function () {
      tut.reset();
      tut.S.shell = ['<span class="prompt">$</span> ./pmon',
                     '<span class="foot">…</span>',
                     '<span class="prompt">$</span> <span class="cursor"> </span>'];
      tut.draw();
      return "zsh";
    }
  };

  var current = -1;
  function activate(index) {
    if (index === current || index < 0 || index >= stepEls.length) return;
    current = index;
    stopTimers();

    stepEls.forEach(function (el, i) { el.classList.toggle("on", i === index); });

    var name = stepEls[index].getAttribute("data-step");
    var shell = ACTIONS[name] ? ACTIONS[name]() : "pmon";
    tutTitle.textContent = shell === "zsh" ? "zsh — process-monitor-go" : "pmon — 12 processes";
    tutStep.textContent = pad(index + 1, 2, true).replace(" ", "0") + " / " + stepEls.length;
    tutName.textContent = name;
    tutBar.style.width = ((index + 1) / stepEls.length * 100).toFixed(1) + "%";
  }

  if ("IntersectionObserver" in window) {
    var io = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) {
        if (en.isIntersecting) activate(stepEls.indexOf(en.target));
      });
    }, { rootMargin: "-45% 0px -45% 0px", threshold: 0 });
    stepEls.forEach(function (el) { io.observe(el); });
  }
  activate(0);

  /* ================= nav, reveals, copy ==================================== */

  var nav = document.getElementById("nav");
  function onScroll() { nav.classList.toggle("stuck", window.scrollY > 12); }
  window.addEventListener("scroll", onScroll, { passive: true });
  onScroll();

  var reveals = document.querySelectorAll(".reveal");
  if (!reduced && "IntersectionObserver" in window) {
    var ro = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) {
        if (en.isIntersecting) { en.target.classList.add("in"); ro.unobserve(en.target); }
      });
    }, { rootMargin: "0px 0px -10% 0px" });
    reveals.forEach(function (el) { ro.observe(el); });
  } else {
    reveals.forEach(function (el) { el.classList.add("in"); });
  }

  document.addEventListener("click", function (e) {
    var b = e.target.closest(".copy");
    if (!b) return;
    var text = b.getAttribute("data-copy");
    var done = function () {
      b.textContent = "copied";
      setTimeout(function () { b.textContent = "copy"; }, 1600);
    };
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(done, function () { b.textContent = "press ⌘C"; });
    } else {
      b.textContent = "press ⌘C";
    }
  });

  /* ================= the field : ambient depth behind the hero ============== */

  (function () {
    var field = document.getElementById("field");
    if (!field || typeof THREE === "undefined") return;

    var small = window.innerWidth < 620;
    var COLSN = small ? 16 : 30, ROWS = small ? 7 : 11, N = COLSN * ROWS;
    var renderer;
    try {
      renderer = new THREE.WebGLRenderer({
        canvas: field, antialias: !small, alpha: true, powerPreference: "low-power"
      });
    } catch (err) { return; }
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, small ? 1.2 : 1.6));
    renderer.setClearColor(0x000000, 0);

    var scene = new THREE.Scene();
    var camera = new THREE.PerspectiveCamera(40, 1, 0.1, 400);
    var mesh = new THREE.InstancedMesh(
      new THREE.BoxGeometry(1, 1, 1),
      new THREE.MeshBasicMaterial({ transparent: true, opacity: 0.5, depthWrite: false }),
      N
    );
    mesh.frustumCulled = false;
    scene.add(mesh);

    var accent = new THREE.Color(token("--accent") || "#4FD1C5");
    var base = new THREE.Color("#2A3138");
    var items = [];
    for (var i = 0; i < N; i++) {
      var heavy = Math.random() < 0.1;
      items.push({
        cpu: heavy ? 0.4 + Math.random() * 0.6 : Math.random() * Math.random() * 0.2,
        h: 0.02, phase: Math.random() * Math.PI * 2,
        c: new THREE.Color()
      });
    }
    items.slice().sort(function (a, b) { return b.cpu - a.cpu; }).forEach(function (it, rank) {
      it.rank = rank;
    });

    var SX = small ? 2.3 : 1.6, SZ = small ? 2.3 : 1.6;
    var dummy = new THREE.Object3D();
    var t = 0;

    function frame(dt) {
      t += dt;
      for (var i = 0; i < N; i++) {
        var it = items[i];
        var col = it.rank % COLSN, row = Math.floor(it.rank / COLSN);
        var x = (col - (COLSN - 1) / 2) * SX;
        var z = (row - (ROWS - 1) / 2) * SZ;
        var target = 0.06 + it.cpu * 5.4 * (0.85 + 0.15 * Math.sin(t * 0.9 + it.phase));
        it.h = lerp(it.h, target, reduced ? 1 : 1 - Math.pow(0.002, dt));
        it.c.copy(it.cpu > 0.65 ? accent : base);

        dummy.position.set(x, it.h / 2, z);
        dummy.scale.set(0.42, Math.max(it.h, 0.02), 0.42);
        dummy.updateMatrix();
        mesh.setMatrixAt(i, dummy.matrix);
        mesh.setColorAt(i, it.c);
      }
      mesh.instanceMatrix.needsUpdate = true;
      if (mesh.instanceColor) mesh.instanceColor.needsUpdate = true;

      var ang = -0.35 + Math.sin(t * 0.06) * 0.16;
      camera.position.set(Math.sin(ang) * 24, 8.5, Math.cos(ang) * 24);
      camera.lookAt(0, 1.6, 0);
      renderer.render(scene, camera);
    }

    function resize() {
      var r = field.getBoundingClientRect();
      var w = Math.max(1, r.width), h = Math.max(1, r.height);
      renderer.setSize(w, h, false);
      camera.aspect = w / h;
      camera.updateProjectionMatrix();
    }
    resize();
    window.addEventListener("resize", resize);
    window.addEventListener("load", resize);
    if ("ResizeObserver" in window) new ResizeObserver(resize).observe(field.parentElement);

    if (reduced) { frame(1); return; }

    var last = performance.now(), running = true;
    new IntersectionObserver(function (en) { running = en[0].isIntersecting; },
      { threshold: 0 }).observe(field);

    (function loop(now) {
      var dt = Math.min((now - last) / 1000, 0.05);
      last = now;
      if (running) frame(dt);
      requestAnimationFrame(loop);
    })(last);
  })();
})();
