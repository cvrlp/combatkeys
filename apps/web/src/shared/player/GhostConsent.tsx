import { Icon } from "@/shared/components/Icon";

const BUTTON =
  "rounded-md border border-panel bg-panel px-4 py-2 text-sm text-fg hover:border-accent/50 hover:text-accent";

export function GhostConsent({ onAnswer }: { onAnswer: (yes: boolean) => void }) {
  return (
    <div
      data-testid="ghost-consent"
      className="flex w-full flex-wrap items-center justify-between gap-4 rounded-xl bg-stripe px-5 py-4 sm:px-6"
    >
      <div className="flex items-center gap-4">
        <Icon name="ghost" className="size-5 text-muted" />
        <div>
          <p>Can other people race against your ghost?</p>
          <p className="text-sm text-muted">
            A ghost replays how you typed. It never shows your name.
          </p>
        </div>
      </div>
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
