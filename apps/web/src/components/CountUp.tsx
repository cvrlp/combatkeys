import { useEffect, useState } from "react";

const DURATION_MS = 700;

function movementReduced() {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

interface CountUpProps {
  from?: number;
  to: number;
  suffix?: string;
}

export function CountUp({ from = 0, to, suffix = "" }: CountUpProps) {
  const [progress, setProgress] = useState(() => (movementReduced() ? 1 : 0));

  useEffect(() => {
    if (movementReduced()) return;
    const start = performance.now();
    let frame = requestAnimationFrame(function step(now) {
      const passed = Math.min(1, Math.max(0, (now - start) / DURATION_MS));
      setProgress(1 - (1 - passed) ** 3);
      if (passed < 1) frame = requestAnimationFrame(step);
    });
    return () => cancelAnimationFrame(frame);
  }, []);

  const text = (value: number) => `${Math.round(value)}${suffix}`;
  return (
    <span className="inline-block" style={{ minWidth: `${text(to).length}ch` }}>
      {text(from + (to - from) * progress)}
    </span>
  );
}
