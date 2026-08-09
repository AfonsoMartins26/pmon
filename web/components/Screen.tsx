"use client";

import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { render, type State } from "@/lib/pmon";

/**
 * Measures how many characters actually fit, so the table can drop columns
 * rather than scroll sideways — the same choice the program makes against the
 * terminal it was given.
 */
export function useCapacity(ref: React.RefObject<HTMLElement | null>) {
  const [cap, setCap] = useState(96);

  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;

    const gauge = document.createElement("span");
    gauge.setAttribute("aria-hidden", "true");
    gauge.textContent = "0123456789";
    gauge.style.cssText = "position:absolute;visibility:hidden;white-space:pre";
    el.appendChild(gauge);

    const measure = () => {
      const per = gauge.getBoundingClientRect().width / 10;
      if (!per) return;
      const cs = getComputedStyle(el);
      const inner =
        el.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
      setCap(Math.max(24, Math.floor(inner / per)));
    };

    measure();
    const ro = new ResizeObserver(measure);
    ro.observe(el);
    return () => {
      ro.disconnect();
      gauge.remove();
    };
  }, [ref]);

  return cap;
}

/** A terminal window: chrome, title, and the program's own output inside. */
export default function Screen({
  state,
  version,
  title,
  className,
}: {
  state: State;
  /** Bumped by the owner whenever the state has changed. */
  version: number;
  title: string;
  className?: string;
}) {
  const bodyRef = useRef<HTMLDivElement>(null);
  const cap = useCapacity(bodyRef);
  const [html, setHtml] = useState("");

  useEffect(() => {
    setHtml(render(state, cap));
  }, [state, version, cap]);

  return (
    <div className={`panel ${className ?? ""}`}>
      <div className="panel-bar">
        <span className="lights">
          <i />
          <i />
          <i />
        </span>
        <span className="panel-title">{title}</span>
      </div>
      <div className="panel-body" ref={bodyRef}>
        <pre dangerouslySetInnerHTML={{ __html: html }} />
      </div>
    </div>
  );
}

/** Drives a state object and re-renders when it is mutated. */
export function useProgram(state: State) {
  const [version, bump] = useState(0);
  const changed = useCallback(() => bump((v) => v + 1), []);
  return { version, changed };
}
