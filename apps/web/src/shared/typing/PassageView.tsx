import { charStatuses, type CharStatus, type EngineState } from "@combatkeys/engine";

const STATUS_CLASS: Record<CharStatus, string> = {
  correct: "text-fg",
  incorrect: "bg-error/20 text-error",
  current: "text-untyped underline decoration-caret decoration-2 underline-offset-8",
  pending: "text-untyped",
};

interface PassageViewProps {
  state: EngineState;
  textId: string;
  ready: boolean;
  hidden?: boolean;
}

export function PassageView({ state, textId, ready, hidden }: PassageViewProps) {
  const statuses = charStatuses(state);
  return (
    <div
      data-testid="typing-area"
      data-text={state.text}
      data-text-id={textId}
      data-ready={ready}
      className={`whitespace-pre-wrap text-xl leading-relaxed transition-opacity duration-150 motion-reduce:transition-none sm:text-3xl ${hidden ? "opacity-0" : ""}`}
    >
      {[...state.text].map((char, i) => (
        <span key={i} data-status={statuses[i]} className={STATUS_CLASS[statuses[i]]}>
          {char}
        </span>
      ))}
    </div>
  );
}
