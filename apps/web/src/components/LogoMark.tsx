interface KeyboardProps {
  bodyClass: string;
  spacebarClass?: string;
  rotate: number;
  outlined?: boolean;
}

function Keyboard({ bodyClass, spacebarClass, rotate, outlined }: KeyboardProps) {
  return (
    <g transform={`rotate(${rotate})`}>
      <rect
        x="-17.5"
        y="-7.5"
        width="35"
        height="15"
        rx="2.5"
        className={outlined ? `${bodyClass} stroke-surface` : bodyClass}
        strokeWidth={outlined ? 1.6 : undefined}
        paintOrder="stroke"
      />
      <line x1="-15.5" x2="15.5" y1="-4" y2="-4" className="stroke-surface" strokeWidth="3" strokeDasharray="3 1" />
      <line x1="-15.5" x2="15.5" y1="0" y2="0" className="stroke-surface" strokeWidth="3" strokeDasharray="3 1" />
      <line
        x1="-15.5"
        x2="15.5"
        y1="4"
        y2="4"
        className="stroke-surface"
        strokeWidth="3"
        strokeDasharray="3 1 3 1 15 1 3 1 3"
      />
      {spacebarClass && <line x1="-7.5" x2="7.5" y1="4" y2="4" className={spacebarClass} strokeWidth="3" />}
    </g>
  );
}

export function LogoMark({ className }: { className?: string }) {
  return (
    <svg viewBox="-24 -24 48 48" aria-hidden="true" className={className}>
      <g transform="scale(1.15)">
        <Keyboard bodyClass="fill-accent" rotate={35} />
        <Keyboard bodyClass="fill-caret" spacebarClass="stroke-accent" rotate={-35} outlined />
      </g>
    </svg>
  );
}
