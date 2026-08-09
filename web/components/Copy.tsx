"use client";

import { useState } from "react";

export default function Copy({ text }: { text: string }) {
  const [label, setLabel] = useState("copy");

  return (
    <button
      className="copy"
      type="button"
      onClick={async () => {
        try {
          await navigator.clipboard.writeText(text);
          setLabel("copied");
          setTimeout(() => setLabel("copy"), 1600);
        } catch {
          setLabel("press ⌘C");
        }
      }}
    >
      {label}
    </button>
  );
}
