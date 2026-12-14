import { MODES, modeToString, type Mode } from "./mode";

const GROUPS = [
  { kind: "time", label: "time" },
  { kind: "words", label: "words" },
  { kind: "passage", label: "book" },
] as const;

const CHOSEN =
  "text-accent [anchor-name:--chosen-mode] not-supports-[anchor-name:--chosen-mode]:border-accent";

interface ModePickerProps {
  selected: Mode;
  onPick: (mode: Mode) => void;
}

export function ModePicker({ selected, onPick }: ModePickerProps) {
  return (
    <div
      role="group"
      aria-label="Kind of test"
      className="relative grid grid-cols-3 gap-3 text-center text-sm max-[22rem]:gap-2 sm:gap-6"
    >
      {GROUPS.map(({ kind, label }) => (
        <div key={kind}>
          <div className="flex border-b-2 border-line">
            {MODES.filter((mode) => mode.kind === kind).map((mode) => {
              const chosen = modeToString(mode) === modeToString(selected);
              return (
                <button
                  key={modeToString(mode)}
                  type="button"
                  aria-label={fullName(mode)}
                  aria-pressed={chosen}
                  onClick={(e) => {
                    e.currentTarget.blur();
                    onPick(mode);
                  }}
                  className={`-mb-0.5 flex-1 cursor-pointer border-b-2 border-transparent px-2 pb-1.5 transition-colors duration-200 max-[22rem]:px-1.5 sm:px-4 ${chosen ? CHOSEN : "text-muted hover:text-fg"}`}
                >
                  {mode.kind === "passage" ? "passage" : mode.length}
                </button>
              );
            })}
          </div>
          <div className="pt-1 text-xs text-untyped">{label}</div>
        </div>
      ))}
      <span
        data-testid="picker-mark"
        className="pointer-events-none absolute right-[anchor(right)] bottom-[anchor(bottom)] left-[anchor(left)] h-0.5 bg-accent transition-[left,right] duration-250 ease-out [position-anchor:--chosen-mode] motion-reduce:transition-none"
      />
    </div>
  );
}

function fullName(mode: Mode): string {
  if (mode.kind === "passage") return "Book passage";
  return `${mode.length} ${mode.kind === "time" ? "seconds" : "words"}`;
}
