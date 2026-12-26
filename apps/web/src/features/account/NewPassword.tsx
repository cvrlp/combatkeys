"use client";

import { useId, useState } from "react";
import { HINT, LABEL, PRIMARY, SECONDARY } from "./form";
import { PASSWORD_RULE, passwordProblem } from "./password";
import { PasswordInput } from "./PasswordInput";
import { MESSAGES } from "./wording";

interface NewPasswordProps {
  submit: string;
  onSave: (password: string) => Promise<boolean>;
  onCancel?: () => void;
}

export function NewPassword({ submit, onSave, onCancel }: NewPasswordProps) {
  const id = useId();
  const [password, setPassword] = useState("");
  const [again, setAgain] = useState("");
  const [tried, setTried] = useState(false);
  const [busy, setBusy] = useState(false);
  const problem = passwordProblem(password);
  const differ = again !== password;

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={async (event) => {
        event.preventDefault();
        setTried(true);
        if (problem || differ || busy) return;
        setBusy(true);
        if (!(await onSave(password))) setBusy(false);
      }}
    >
      <div>
        <label htmlFor={`${id}-new`} className={LABEL}>
          new password
        </label>
        <PasswordInput
          id={`${id}-new`}
          required
          autoFocus
          autoComplete="new-password"
          aria-invalid={tried && problem !== null}
          aria-describedby={`${id}-rule`}
          value={password}
          onChange={(event) => setPassword(event.target.value)}
        />
        <p id={`${id}-rule`} className={`${HINT} ${tried && problem ? "text-error" : "text-muted"}`}>
          {PASSWORD_RULE}
        </p>
      </div>
      <div>
        <label htmlFor={`${id}-again`} className={LABEL}>
          new password again
        </label>
        <PasswordInput
          id={`${id}-again`}
          required
          autoComplete="new-password"
          aria-invalid={tried && differ}
          value={again}
          onChange={(event) => setAgain(event.target.value)}
        />
        {tried && differ && <p className={`${HINT} text-error`}>{MESSAGES.passwordsDiffer}</p>}
      </div>
      <div className={onCancel && "grid grid-cols-2 gap-2"}>
        {onCancel && (
          <button type="button" onClick={onCancel} className={SECONDARY}>
            Cancel
          </button>
        )}
        <button type="submit" disabled={busy} className={`${PRIMARY} w-full`}>
          {submit}
        </button>
      </div>
    </form>
  );
}
