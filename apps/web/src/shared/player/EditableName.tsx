import { useId, useState, type KeyboardEvent } from "react";
import { Icon } from "@/shared/components/Icon";
import { setNickname } from "./session";

export function EditableName({ nickname, suffix }: { nickname: string; suffix?: string }) {
  const [view, setView] = useState<"unopened" | "editing" | "closed">("unopened");

  if (view === "editing") {
    return <NameEditor nickname={nickname} onClose={() => setView("closed")} />;
  }
  return (
    <button
      type="button"
      title="Change your name"
      autoFocus={view === "closed"}
      onClick={() => setView("editing")}
      className="group min-w-0 cursor-pointer [text-align:inherit] wrap-anywhere decoration-muted underline-offset-4 outline-none focus-visible:underline"
    >
      {nickname}
      {suffix && " "}
      <span className="whitespace-nowrap text-muted">
        {suffix}
        <Icon
          name="pencil"
          className={`mb-0.5 ml-2 inline size-3.5 transition-colors group-hover:text-accent group-focus-visible:text-accent ${suffix ? "" : "-mr-5.5"}`}
        />
      </span>
    </button>
  );
}

const RULE = "3–20 letters, numbers, _ or -";

const NOTE = {
  editing: RULE,
  saving: RULE,
  "not-allowed": `Not allowed. Use ${RULE}`,
  blocked: "That name isn't allowed.",
  taken: "That name is taken.",
  failed: "Couldn't save your name. Try again.",
};

function NameEditor({ nickname, onClose }: { nickname: string; onClose: () => void }) {
  const [draft, setDraft] = useState(nickname);
  const [status, setStatus] = useState<keyof typeof NOTE>("editing");
  const noteId = useId();
  const refused = status !== "editing" && status !== "saving";

  async function save() {
    if (status === "saving") return;
    const wanted = draft.trim();
    if (wanted === nickname) {
      onClose();
      return;
    }
    setStatus("saving");
    const outcome = await setNickname(wanted);
    if (outcome === "saved") onClose();
    else setStatus(outcome);
  }

  function cancelOnEscape(event: KeyboardEvent) {
    if (event.key === "Escape") onClose();
  }

  return (
    <form
      className="min-w-0 flex-1"
      onSubmit={(event) => {
        event.preventDefault();
        void save();
      }}
    >
      <input
        aria-label="Your name"
        aria-describedby={noteId}
        aria-invalid={refused}
        autoFocus
        autoComplete="off"
        spellCheck={false}
        enterKeyHint="done"
        maxLength={20}
        readOnly={status === "saving"}
        value={draft}
        onChange={(event) => {
          setDraft(event.target.value);
          setStatus("editing");
        }}
        onFocus={(event) => event.target.select()}
        onKeyDown={cancelOnEscape}
        className="-my-1 -ml-1 block w-full max-w-60 rounded bg-surface px-1 py-1 ring-1 ring-line outline-none selection:bg-accent selection:text-surface focus:ring-muted aria-invalid:ring-error"
      />
      <p
        id={noteId}
        aria-live="polite"
        className={`mt-2 text-xs ${refused ? "text-error" : "text-muted"}`}
      >
        {NOTE[status]}
      </p>
    </form>
  );
}
