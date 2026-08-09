export default function Footer() {
  return (
    <footer>
      <div className="wrap">
        <div className="foot-grid">
          <div className="foot-brand">
            <a className="brand" href="#top"><span className="dot" />pmon</a>
            <p>
              A terminal process monitor with actions. Written in Go with Bubble Tea and gopsutil.
            </p>
          </div>
          <div className="foot-col">
            <h4>Tour</h4>
            <a href="#tutorial">The tutorial</a>
            <a href="#keys">Every key</a>
            <a href="#inside">Inside</a>
          </div>
          <div className="foot-col">
            <h4>Start</h4>
            <a href="#install">Install</a>
            <a href="#top">Try the table</a>
          </div>
          <div className="foot-col">
            <h4>Runs on</h4>
            <span>macOS</span>
            <span>Linux</span>
            <span>Go 1.22+</span>
          </div>
        </div>
        <div className="foot-end">
          <span>github.com/AfonsoMartins26/pmon</span>
          <span>↑ ↓/j navigate · k SIGTERM · r renice · / search · q quit</span>
        </div>
      </div>
    </footer>
  );
}
