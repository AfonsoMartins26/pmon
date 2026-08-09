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

  /* ================= the playable terminal ================================= */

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

  var S = {
    procs: SEED.map(function (p) {
      return { pid: p[0], user: p[1], name: p[2], cmd: p[3], cpu: p[4], mem: p[5], nice: p[6] };
    }),
    key: "cpu", desc: true, filter: "", mode: "normal",
    cursor: 0, selectedPid: 0, pinned: false,
    target: null, signal: "", niceInput: "", dialogError: "",
    status: "", hist: []
  };

  var out = document.getElementById("heroOut");
  var play = document.getElementById("play");
  var hint = document.getElementById("playHint");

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
      return a.pid - b.pid;   /* stable tiebreak, exactly as the program does */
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

  var COLS = { cpu: "CPU%", mem: "MEM%", pid: "PID", name: "COMMAND", user: "USER" };

  /* How many characters actually fit. The real program asks the terminal; here
     we measure the box, and drop columns rather than scroll sideways. */
  var gauge = null;
  function capacity() {
    var box = out.parentElement;
    if (!gauge) {
      gauge = document.createElement("span");
      gauge.textContent = "0123456789";
      gauge.style.cssText = "position:absolute;visibility:hidden;white-space:pre";
      box.appendChild(gauge);
    }
    var per = gauge.getBoundingClientRect().width / 10;
    if (!per) return 96;
    var cs = getComputedStyle(box);
    var inner = box.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
    return Math.max(24, Math.floor(inner / per));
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
    var full = cap >= 84;      /* user column and full command paths          */
    var wide = cap >= 52;      /* user column                                 */

    var sys = 0;
    for (var i = 0; i < S.procs.length; i++) sys += S.procs[i].cpu;
    sys = Math.min(99, sys / 1.9);

    var arrow = S.desc ? "↓" : "↑";
    function head(label) {
      return label === COLS[S.key] ? label + " " + arrow : label + "  ";
    }

    var lines = [];
    var head1 = "CPU " + pad(sys.toFixed(1), 5, true) + "% " +
      '<span class="val">' + spark(S.hist, full ? 10 : 4) + "</span>" +
      "  MEM  69.2% " + '<span class="val">' + (full ? "▅▅▅▅▅▄▄▅▅▅" : "▅▅▅▅") + "</span>";
    if (full) head1 += " (16.6 GiB / 24.0 GiB)";
    lines.push('<span class="hdr">' + head1 + "</span>");

    if (S.mode === "search") {
      lines.push('<span class="val">Search: ' + esc(S.filter) + '<span class="cursor">▏</span></span>');
    }
    if (S.mode === "kill" && S.target) {
      var kl = full
        ? ["Confirm " + S.signal, "PID: " + S.target.pid + "  User: " + S.target.user,
           "Command: " + S.target.cmd, "s/y/Enter confirms • Esc/n/other key cancels"]
        : ["Confirm " + S.signal, "PID: " + S.target.pid, "User: " + S.target.user,
           "Command: " + S.target.name, "s/y/Enter confirms", "Esc/n/other key cancels"];
      lines = lines.concat(box(kl, "warn", cap));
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
      ? pad(head("PID"), 9, true) + " " + pad(head("USER"), 11) + pad(head("CPU%"), 7, true) +
        pad(head("MEM%"), 8, true) + " " + head("COMMAND")
      : wide
        ? pad(head("PID"), 7, true) + " " + pad(head("USER"), 10) + pad(head("CPU%"), 7, true) +
          pad(head("MEM%"), 7, true) + " " + head("COMMAND")
        : pad(head("PID"), 7, true) + pad(head("CPU%"), 7, true) + pad(head("MEM%"), 7, true) +
          " " + head("COMMAND");
    lines.push('<span class="hdr">' + header + "</span>");

    var show = Math.min(7, list.length);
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
      if (r === S.cursor) lines.push('<span class="sel">&gt;' + esc(row) + "</span>");
      else lines.push(" " + esc(row));
    }
    if (!list.length) {
      lines.push('<span class="foot">' + (S.filter ? "No processes match the filter." : "No processes found.") + "</span>");
    }

    var status = list.length + " processes";
    if (S.filter) {
      status = full
        ? list.length + " of " + S.procs.length + ' processes • filter: "' + S.filter + '"'
        : list.length + " of " + S.procs.length + ' • "' + S.filter + '"';
    }
    if (S.status) status = S.status;
    lines.push('<span class="foot">' + esc(status.slice(0, cap - 1)) + "</span>");

    var keyline = full
      ? "↑ ↓/j navigate  •  k SIGTERM K SIGKILL r renice  •  c/m/p/n/u sort  •  / search  •  q quit"
      : "↑↓/j move • k/K signal • r renice • c/m/p/n/u sort • / search • q quit";
    lines.push('<span class="foot wrapline">' + keyline + "</span>");

    out.innerHTML = lines.join("\n");
  }

  function sortBy(key) {
    if (S.key === key) S.desc = !S.desc;
    else { S.key = key; S.desc = (key === "cpu" || key === "mem"); }
    S.status = "";
  }

  function apply(signal) {
    var t = S.target;                       /* captured when the dialog opened */
    S.procs = S.procs.filter(function (p) { return p.pid !== t.pid; });
    S.status = "Sent " + signal + " to process " + t.pid + ".";
    S.pinned = false;
    S.mode = "normal"; S.target = null;
  }

  function keyDown(e) {
    var k = e.key;
    if (k === "Tab") return;                 /* leave focus escape working     */
    e.preventDefault();
    S.status = "";

    if (S.mode === "search") {
      if (k === "Escape") { S.filter = ""; S.mode = "normal"; }
      else if (k === "Enter") { S.mode = "normal"; }
      else if (k === "Backspace") { S.filter = S.filter.slice(0, -1); }
      else if (k.length === 1) { S.filter += k; }   /* every key is literal    */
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

    var list = visible();
    var move = 0;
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
    else if (k === "/") { S.mode = "search"; }
    else if (k === "k" || k === "K") {
      if (list.length) {
        S.target = list[Math.min(S.cursor, list.length - 1)];
        S.signal = k === "K" ? "SIGKILL" : "SIGTERM";
        S.mode = "kill";
      }
    } else if (k === "r") {
      if (list.length) {
        S.target = list[Math.min(S.cursor, list.length - 1)];
        S.niceInput = ""; S.dialogError = ""; S.mode = "renice";
      }
    } else if (k === "q") {
      S.status = "q quits the real program. This one stays.";
    }

    if (move) {
      S.pinned = true;
      S.cursor = clamp(S.cursor + move, 0, Math.max(0, list.length - 1));
    }
    if (S.pinned && list.length) {
      var l2 = visible();
      S.cursor = clamp(S.cursor, 0, l2.length - 1);
      S.selectedPid = l2[S.cursor].pid;
    }
    draw();
  }

  play.addEventListener("keydown", keyDown);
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
    keyDown({ key: b.getAttribute("data-key"), preventDefault: function () {} });
  });

  /* Processes drift and occasionally reshuffle, as they do on a real machine. */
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

  draw();
  if (!reduced) {
    var timer = null;
    new IntersectionObserver(function (en) {
      if (en[0].isIntersecting && !timer) timer = setInterval(tick, 1000);
      else if (!en[0].isIntersecting && timer) { clearInterval(timer); timer = null; }
    }, { threshold: 0.04 }).observe(play);
  }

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
  window.addEventListener("resize", function () { measure(); readScroll(); paintBar(); draw(); });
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
