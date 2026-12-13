const BUTTON =
  "rounded-md border border-panel bg-panel px-4 py-2 text-sm text-fg hover:border-accent/50 hover:text-accent";

export function GhostConsent({ onAnswer }: { onAnswer: (yes: boolean) => void }) {
  return (
    <div data-testid="ghost-consent" className="flex flex-wrap items-center gap-4">
      <p className="text-sm">
        Let your typing tests and races appear as anonymous ghosts for other players?
      </p>
      <div className="flex gap-2">
        <button type="button" onClick={() => onAnswer(true)} className={BUTTON}>
          Yes
        </button>
        <button type="button" onClick={() => onAnswer(false)} className={BUTTON}>
          No
        </button>
      </div>
    </div>
  );
}
