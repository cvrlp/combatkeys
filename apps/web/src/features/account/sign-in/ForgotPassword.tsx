"use client";

import { useId, useState } from "react";
import {
  FAILURE,
  HEADING,
  INPUT,
  LABEL,
  PRIMARY,
  SECTION,
  TEXT_BUTTON,
} from "@/features/account/form";
import { sendPasswordReset } from "@/features/account/signIn";
import { MESSAGES } from "@/features/account/wording";

export function ForgotPassword({ onBack }: { onBack: () => void }) {
  const id = useId();
  const [email, setEmail] = useState("");
  const [state, setState] = useState<"ready" | "sending" | "sent" | "failed">("ready");

  async function send() {
    if (state === "sending") return;
    setState("sending");
    try {
      await sendPasswordReset(email.trim());
      setState("sent");
    } catch {
      setState("failed");
    }
  }

  return (
    <section aria-labelledby={`${id}-heading`} className={SECTION}>
      <h2 id={`${id}-heading`} className={HEADING}>
        reset password
      </h2>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          void send();
        }}
      >
        <div>
          <label htmlFor={`${id}-email`} className={LABEL}>
            email
          </label>
          <input
            id={`${id}-email`}
            type="email"
            required
            autoFocus
            autoComplete="email"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            className={INPUT}
          />
        </div>
        <div>
          <button type="submit" disabled={state === "sending"} className={`${PRIMARY} w-full`}>
            Send reset link
          </button>
          {state === "failed" && (
            <p role="alert" className={FAILURE}>
              Couldn&apos;t send the link. Try again.
            </p>
          )}
        </div>
      </form>
      <p role="status" className="text-sm leading-normal text-muted empty:hidden">
        {state === "sent" ? MESSAGES.resetSent : ""}
      </p>
      <button type="button" onClick={onBack} className={`${TEXT_BUTTON} self-start`}>
        back to sign in
      </button>
    </section>
  );
}
