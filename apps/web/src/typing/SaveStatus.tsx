import { GhostConsent } from "@/player/GhostConsent";
import type { SaveResult } from "./useSaveResult";

const MESSAGE = {
  saving: "Saving...",
  saved: "Saved",
  abandoned: "Not saved: you stopped before the time ran out.",
  error: "Couldn't save your result.",
};

export function SaveStatus({ status, answerConsent, retry }: SaveResult) {
  if (status === "idle") return null;
  if (status === "asking-consent") return <GhostConsent onAnswer={answerConsent} />;
  return (
    <div className="flex items-center gap-4">
      <p
        data-testid="save-status"
        role="status"
        className={`text-sm ${status === "error" ? "text-error" : "text-muted"}`}
      >
        {MESSAGE[status]}
      </p>
      {status === "error" && (
        <button
          type="button"
          onClick={retry}
          className="rounded-md border border-panel bg-panel px-4 py-2 text-sm text-fg hover:border-accent/50 hover:text-accent"
        >
          Retry
        </button>
      )}
    </div>
  );
}
