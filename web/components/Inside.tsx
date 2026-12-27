const FACTS: Array<[string, string]> = [
  ["~100 ms", "to scan 800 processes on macOS"],
  ["1 s", "refresh, without blocking a keypress"],
  ["7", "packages, each with one job"],
  ["0", "tests that touch a real process"],
];

const ARCH: Array<[string, string]> = [
  ["cmd/pmon", "starts the Bubble Tea program"],
  ["internal/proc", "collects OS state via gopsutil; %CPU by delta"],
  ["internal/actions", "signals and priorities via syscalls, behind an interface"],
  ["internal/demo", "a simulated machine for pmon --demo"],
  ["internal/view", "sorting and filtering — pure functions, no I/O"],
  ["internal/ui", "the model: table, modes, dialogs"],
  ["internal/sparkline", "ring buffer and rendering with ▁▂▃▄▅▆▇█"],
];

export default function Inside() {
  return (
    <section id="inside" style={{ padding: "96px 0" }}>
      <div className="wrap">
        <div className="sec-head">
          <span className="tag">Inside</span>
          <h2>Built to stay out of its own way</h2>
          <p>
            Collection runs inside a command, never in the update loop, so the interface keeps
            answering keys while a scan is in flight.
          </p>
        </div>

        <div className="facts">
          {FACTS.map(([n, l]) => (
            <div className="fact" key={l}>
              <span className="n">{n}</span>
              <span className="l">{l}</span>
            </div>
          ))}
        </div>

        <div className="arch">
          {ARCH.map(([pkg, what]) => (
            <div key={pkg}>
              <b>{pkg}</b> <i>· {what}</i>
            </div>
          ))}
        </div>

        <p className="note" style={{ marginTop: 34 }}>
          On macOS there is no <span className="kbd">/proc</span>, so PPID, user, nice and status
          come from a single batched <span className="kbd">ps</span> call rather than one
          subprocess per PID. That is what keeps a scan of 800 processes near 100 ms — comfortably
          under the one-second refresh.
        </p>
      </div>
    </section>
  );
}
