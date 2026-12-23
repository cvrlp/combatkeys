import Link from "next/link";
import { GhostConsent } from "@/shared/player/GhostConsent";
import { useKnownPlayer } from "@/shared/player/useKnownPlayer";
import type { SaveResult } from "./useSaveResult";

const MESSAGE = {
  saving: "Saving...",
  saved: "Saved",
  abandoned: "Not saved: you stopped before the time ran out.",
  error: "Couldn't save your result.",
};

type SaveStatusProps = Pick<SaveResult, "status" | "answerConsent" | "retry">;

export function SaveStatus({ status, answerConsent, retry }: SaveStatusProps) {
  const player = useKnownPlayer();
  if (status === "idle") return null;
  if (status === "asking-consent") return <GhostConsent onAnswer={answerConsent} />;
  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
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
      {status === "saved" && player?.kind === "guest" && (
        <p className="text-sm text-muted">
          <Link href="/sign-in?next=/" className="text-accent hover:underline">
            Create an account
          </Link>{" "}
          to keep your history and get on the leaderboards.
        </p>
      )}
    </div>
  );
}
