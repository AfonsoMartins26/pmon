import Copy from "./Copy";

const CMDS: Array<[string, string]> = [
  ["Run it from the source tree", "go run ./cmd/pmon"],
  ["Or build a binary and keep it", "go build -o pmon ./cmd/pmon"],
  ["Run the tests — none of them signal a real process", "go test ./..."],
];

export default function Install() {
  return (
    <section id="install" style={{ padding: "96px 0 20px" }}>
      <div className="wrap">
        <div className="sec-head">
          <span className="tag">Install</span>
          <h2>Two commands</h2>
          <p>
            Requires Go 1.24.2 or newer. Acting on a process owned by another user may need{" "}
            <span className="kbd">sudo</span> — pmon tells you when the system refuses, and which
            case it was.
          </p>
        </div>

        <div className="install">
          {CMDS.map(([title, cmd]) => (
            <div className="cmd" key={cmd}>
              <div className="t">{title}</div>
              <div className="c">
                <span className="prompt">$</span>
                <code>{cmd}</code>
                <Copy text={cmd} />
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
