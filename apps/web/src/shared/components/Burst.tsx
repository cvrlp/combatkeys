const COLORS = [
  "border-accent text-accent",
  "border-accent-bright text-accent-bright",
  "border-fg text-fg",
];
const PIECES = 32;

const pieces = Array.from({ length: PIECES }, (_, i) => {
  const angle = (2 * Math.PI * i) / PIECES + ((i * 7) % 5) * 0.06;
  const reach = 80 + ((i * 53) % 130);
  const x = Math.round(Math.cos(angle) * reach * 1.5);
  return {
    symbol: i % 2 === 0 ? null : i % 4 === 1 ? "<" : "|",
    color: COLORS[i % COLORS.length],
    style: {
      "--x": `clamp(-55vw, ${x}px, 55vw)`,
      "--y": `${Math.round(Math.sin(angle) * reach)}px`,
      "--turn": `${x}deg`,
      animationDuration: `${1100 + ((i * 97) % 500)}ms`,
    },
  };
});

interface BurstProps {
  className: string;
  delayMs: number;
}

export function Burst({ className, delayMs }: BurstProps) {
  return (
    <span
      data-testid="burst"
      aria-hidden="true"
      className={`pointer-events-none absolute z-10 size-0 motion-reduce:hidden ${className}`}
    >
      {pieces.map(({ symbol, color, style }, i) => (
        <span
          key={i}
          style={{ ...style, animationDelay: `${delayMs}ms` }}
          className={`absolute animate-burst text-sm leading-none font-medium ${color} ${symbol ? "" : "size-2.5 rounded-[3px] border-2"}`}
        >
          {symbol}
        </span>
      ))}
    </span>
  );
}
