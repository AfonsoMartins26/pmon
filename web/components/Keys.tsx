const LEFT: Array<[string[], React.ReactNode]> = [
  [["↑"], "Move the selection up"],
  [["↓", "j"], "Move the selection down"],
  [["pgup"], "Move by one screen"],
  [["home"], "Jump to the first or last process"],
  [["/"], "Start filtering; type to narrow the list"],
  [["q"], "Quit"],
];

const RIGHT: Array<[string[], React.ReactNode]> = [
  [["c"], "Sort by CPU. Press again to reverse"],
  [["m"], "Sort by memory"],
  [["p"], "Sort by PID"],
  [["n", "u"], "Sort by name, or by owner"],
  [["k"], <>Send <b>SIGTERM</b>, behind a confirmation</>],
  [["K", "r"], <>Send <b>SIGKILL</b>, or change the nice value</>],
];

function Column({ rows }: { rows: Array<[string[], React.ReactNode]> }) {
  return (
    <div>
      {rows.map(([keys, desc], i) => (
        <div className="krow" key={i}>
          <span className="kk">
            {keys.map((k) => <span className="kbd" key={k}>{k}</span>)}
          </span>
          <span className="d">{desc}</span>
        </div>
      ))}
    </div>
  );
}

export default function Keys() {
  return (
    <section id="keys" style={{ padding: "96px 0" }}>
      <div className="wrap">
        <div className="sec-head">
          <span className="tag">Reference</span>
          <h2>Every key on one screen</h2>
          <p>There is no help screen because nothing is hidden. This is the whole map.</p>
        </div>
        <div className="keys-grid">
          <Column rows={LEFT} />
          <Column rows={RIGHT} />
        </div>
        <p className="note">
          In vim <span className="kbd">k</span> moves up; here it sends SIGTERM. A key that
          destroys should be reachable without a modifier, so moving up stayed on{" "}
          <span className="kbd">↑</span>. Muscle memory costs you one confirmation dialog, which
          any key dismisses.
        </p>
      </div>
    </section>
  );
}
