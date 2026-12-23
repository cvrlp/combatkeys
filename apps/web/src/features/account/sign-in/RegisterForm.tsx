"use client";

import { useId, useState } from "react";
import { FAILURE, HEADING, HINT, INPUT, LABEL, PRIMARY, SECTION } from "@/features/account/form";
import { PASSWORD_RULE, passwordProblem } from "@/features/account/password";
import { PasswordInput } from "@/features/account/PasswordInput";
import { register, type SignInOutcome } from "@/features/account/signIn";
import { UsernameField, useUsernameProblem } from "@/features/account/UsernameField";
import { MESSAGES } from "@/features/account/wording";
import { useCaptcha } from "./Captcha";

type Field = "email" | "password" | "repeat";

export function RegisterForm({ onOutcome }: { onOutcome: (outcome: SignInOutcome) => void }) {
  const id = useId();
  const captcha = useCaptcha();
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [emailAgain, setEmailAgain] = useState("");
  const [password, setPassword] = useState("");
  const [passwordAgain, setPasswordAgain] = useState("");
  const [left, setLeft] = useState<Set<Field>>(new Set());
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  const nameProblem = useUsernameProblem(username);

  const emailsDiffer = emailAgain !== "" && email.trim() !== emailAgain.trim();
  const passwordWeak = passwordProblem(password) !== null;
  const passwordsDiffer = passwordAgain !== "" && password !== passwordAgain;
  const shown = (field: Field) => left.has(field);

  function leave(field: Field) {
    setLeft((fields) => new Set(fields).add(field));
  }

  async function send() {
    setLeft(new Set<Field>(["email", "password", "repeat"]));
    if (busy || nameProblem || emailsDiffer || passwordWeak || passwordsDiffer) return;
    if (email.trim() !== emailAgain.trim() || password !== passwordAgain) return;
    if (!captcha.token) {
      setFailure(MESSAGES.captchaFailed);
      captcha.reset();
      return;
    }
    setBusy(true);
    setFailure(null);
    const outcome = await register({
      username,
      email: email.trim(),
      password,
      captchaToken: captcha.token,
    });
    captcha.reset();
    if (outcome.kind === "signed-in") {
      onOutcome(outcome);
      return;
    }
    setBusy(false);
    if (outcome.kind === "error") setFailure(outcome.message);
  }

  return (
    <section aria-labelledby={`${id}-heading`} className={SECTION}>
      <h2 id={`${id}-heading`} className={HEADING}>
        create account
      </h2>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          void send();
        }}
      >
        <UsernameField value={username} problem={nameProblem} onChange={setUsername} />
        <div>
          <label htmlFor={`${id}-email`} className={LABEL}>
            email
          </label>
          <input
            id={`${id}-email`}
            type="email"
            required
            autoComplete="email"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            className={INPUT}
          />
        </div>
        <div>
          <label htmlFor={`${id}-email-again`} className={LABEL}>
            email again
          </label>
          <input
            id={`${id}-email-again`}
            type="email"
            required
            autoComplete="email"
            aria-invalid={shown("email") && emailsDiffer}
            aria-describedby={`${id}-email-again-hint`}
            value={emailAgain}
            onChange={(event) => setEmailAgain(event.target.value)}
            onBlur={() => leave("email")}
            className={INPUT}
          />
          <p id={`${id}-email-again-hint`} className={`${HINT} text-error empty:hidden`}>
            {shown("email") && emailsDiffer ? MESSAGES.emailsDiffer : ""}
          </p>
        </div>
        <div>
          <label htmlFor={`${id}-password`} className={LABEL}>
            password
          </label>
          <PasswordInput
            id={`${id}-password`}
            required
            autoComplete="new-password"
            aria-invalid={shown("password") && passwordWeak}
            aria-describedby={`${id}-password-hint`}
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            onBlur={() => leave("password")}
          />
          <p
            id={`${id}-password-hint`}
            className={`${HINT} ${shown("password") && passwordWeak ? "text-error" : "text-muted"}`}
          >
            {PASSWORD_RULE}
          </p>
        </div>
        <div>
          <label htmlFor={`${id}-password-again`} className={LABEL}>
            password again
          </label>
          <PasswordInput
            id={`${id}-password-again`}
            required
            autoComplete="new-password"
            aria-invalid={shown("repeat") && passwordsDiffer}
            aria-describedby={`${id}-password-again-hint`}
            value={passwordAgain}
            onChange={(event) => setPasswordAgain(event.target.value)}
            onBlur={() => leave("repeat")}
          />
          <p id={`${id}-password-again-hint`} className={`${HINT} text-error empty:hidden`}>
            {shown("repeat") && passwordsDiffer ? MESSAGES.passwordsDiffer : ""}
          </p>
        </div>
        {captcha.box}
        <div>
          <button type="submit" disabled={busy} className={`${PRIMARY} mt-2 w-full`}>
            Create account
          </button>
          {failure && (
            <p role="alert" className={FAILURE}>
              {failure}
            </p>
          )}
        </div>
      </form>
    </section>
  );
}
