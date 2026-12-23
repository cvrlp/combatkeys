"use client";

import { useEffect, useId, useState } from "react";
import { api } from "@/shared/api/client";
import { HINT, INPUT, LABEL } from "./form";
import { MESSAGES, USERNAME_RULE } from "./wording";

type Problem = "invalid" | "not_allowed" | "taken";

const SHOWN: Record<Problem, string> = {
  invalid: USERNAME_RULE,
  not_allowed: MESSAGES.nameBlocked,
  taken: MESSAGES.nameTaken,
};

export function useUsernameProblem(name: string): Problem | null {
  const [checked, setChecked] = useState<{ name: string; problem: Problem | null } | null>(null);

  useEffect(() => {
    if (name === "") return;
    let live = true;
    const timer = setTimeout(async () => {
      try {
        const { data } = await api.GET("/v1/usernames/{name}", { params: { path: { name } } });
        if (live && data) setChecked({ name, problem: data.problem });
      } catch {}
    }, 300);
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [name]);

  return checked?.name === name ? checked.problem : null;
}

interface UsernameFieldProps {
  value: string;
  problem: Problem | null;
  onChange: (name: string) => void;
  autoFocus?: boolean;
  disabled?: boolean;
}

export function UsernameField({ value, problem, onChange, autoFocus, disabled }: UsernameFieldProps) {
  const id = useId();
  return (
    <div>
      <label htmlFor={id} className={LABEL}>
        username
      </label>
      <input
        id={id}
        type="text"
        required
        autoComplete="username"
        spellCheck={false}
        autoCapitalize="off"
        maxLength={16}
        autoFocus={autoFocus}
        disabled={disabled}
        aria-invalid={problem !== null}
        aria-describedby={`${id}-hint`}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        className={INPUT}
      />
      <p
        id={`${id}-hint`}
        aria-live="polite"
        className={`${HINT} ${problem ? "text-error" : "text-muted"}`}
      >
        {problem ? SHOWN[problem] : USERNAME_RULE}
      </p>
    </div>
  );
}
