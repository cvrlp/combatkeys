import { Picker, PickerGroup, pickerOption } from "@/shared/components/Picker";
import { MODES, fullName, modeToString, type Mode } from "@/shared/typing/mode";

const GROUPS = [
  { kind: "time", label: "time" },
  { kind: "words", label: "words" },
  { kind: "passage", label: "book" },
] as const;

interface ModePickerProps {
  selected: Mode;
  onPick: (mode: Mode) => void;
}

export function ModePicker({ selected, onPick }: ModePickerProps) {
  return (
    <Picker label="Kind of test" className="grid grid-cols-3 gap-3 max-[22rem]:gap-2 sm:gap-6">
      {GROUPS.map(({ kind, label }) => (
        <PickerGroup key={kind} label={label}>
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
                className={`px-2 max-[22rem]:px-1.5 sm:px-4 ${pickerOption(chosen)}`}
              >
                {mode.kind === "passage" ? "passage" : mode.length}
              </button>
            );
          })}
        </PickerGroup>
      ))}
    </Picker>
  );
}
