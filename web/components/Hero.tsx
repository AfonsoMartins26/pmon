"use client";

import { useEffect, useRef, useState } from "react";
import Screen, { useProgram } from "./Screen";
import Field from "./Field";
import { initialState, send, tick } from "@/lib/pmon";

const CAPS: Array<{ key: string; label: string; hint: string; hot?: boolean }> = [
  { key: "c", label: "c", hint: "cpu" },
  { key: "m", label: "m", hint: "mem" },
  { key: "/", label: "/", hint: "search" },
  { key: "ArrowDown", label: "↓", hint: "down" },
  { key: "k", label: "k", hint: "sigterm", hot: true },
  { key: "K", label: "K", hint: "sigkill", hot: true },
  { key: "r", label: "r", hint: "renice" },
];

export default function Hero() {
  const stateRef = useRef(initialState(6));
  const { version, changed } = useProgram(stateRef.current);
  const [live, setLive] = useState(false);
  const panelRef = useRef<HTMLDivElement>(null);

  /* The table keeps refreshing on its own, exactly as the program does. */
  useEffect(() => {
    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduced) return;
    const el = panelRef.current;
    if (!el) return;

    let timer: ReturnType<typeof setInterval> | null = null;
    const io = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting && !timer) {
          timer = setInterval(() => {
            tick(stateRef.current);
            changed();
          }, 1000);
        } else if (!entry.isIntersecting && timer) {
          clearInterval(timer);
          timer = null;
        }
      },
      { threshold: 0.05 }
    );
    io.observe(el);
    return () => {
      io.disconnect();
      if (timer) clearInterval(timer);
    };
  }, [changed]);

  const press = (key: string) => {
    send(stateRef.current, key);
    changed();
  };

  return (
    <header className="hero" id="top">
      <Field />
      <div className="wrap">
        <span className="eyebrow">
          <b>Go</b> · macOS &amp; Linux · one binary
        </span>
        <h1>
          A process monitor
          <br />
          that <span className="fade">does something</span>
        </h1>
        <p className="sub">
          htop shows you the runaway process. pmon lets you end it — send it a signal or change
          its priority without ever leaving the table.
        </p>
        <div className="hero-cta">
          <a className="btn solid" href="#install">
            Install pmon
          </a>
          <a className="btn" href="#tutorial">
            Take the tour ↓
          </a>
        </div>

        <div
          className={`hero-panel${live ? " live" : ""}`}
          ref={panelRef}
          tabIndex={0}
          role="application"
          aria-label="A working pmon. Use the documented keys to sort, search, kill and renice simulated processes."
          onFocus={() => setLive(true)}
          onBlur={() => setLive(false)}
          onKeyDown={(e) => {
            if (e.key === "Tab") return;
            e.preventDefault();
            press(e.key);
          }}
        >
          <Screen state={stateRef.current} version={version} title="zsh — pmon" />
        </div>

        <p className="hero-note">
          {live ? (
            <span className="on">Listening — try c, m, /, k, r</span>
          ) : (
            "Click the table and use the real keys"
          )}
        </p>

        <div className="keycaps">
          {CAPS.map((c) => (
            <button
              key={c.key}
              type="button"
              className={`cap${c.hot ? " hot" : ""}`}
              onClick={() => {
                panelRef.current?.focus();
                press(c.key);
              }}
            >
              {c.label}
              <small>{c.hint}</small>
            </button>
          ))}
        </div>
      </div>
    </header>
  );
}
