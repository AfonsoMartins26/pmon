"use client";

import { useEffect, useState } from "react";

export default function Nav() {
  const [stuck, setStuck] = useState(false);

  useEffect(() => {
    const onScroll = () => setStuck(window.scrollY > 12);
    onScroll();
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);

  return (
    <nav className={`nav${stuck ? " stuck" : ""}`}>
      <div className="nav-inner">
        <a className="brand" href="#top"><span className="dot" />pmon</a>
        <div className="nav-links">
          <a href="#tutorial">Tutorial</a>
          <a href="#keys">Keys</a>
          <a href="#inside">Inside</a>
        </div>
        <a className="btn solid" href="#install">Get started</a>
      </div>
    </nav>
  );
}
