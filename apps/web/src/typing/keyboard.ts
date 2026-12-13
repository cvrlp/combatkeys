import { BACKSPACE, isPrintableAscii } from "@combatkeys/engine";

export interface KeyLike {
  key: string;
  ctrlKey: boolean;
  metaKey: boolean;
  altKey: boolean;
  isComposing: boolean;
}

export function toEngineKey(e: KeyLike): string | null {
  if (e.isComposing) return null;
  if (e.metaKey) return null;

  const altGr = e.ctrlKey && e.altKey;
  if (e.ctrlKey && !altGr) return null;

  if (e.key === "Backspace") {
    return e.ctrlKey || e.altKey ? null : BACKSPACE;
  }

  return isPrintableAscii(e.key) ? e.key : null;
}

export function isTextEntry(target: EventTarget | null): boolean {
  return (
    target instanceof HTMLElement &&
    (target.isContentEditable || target.matches("input, textarea, select"))
  );
}
