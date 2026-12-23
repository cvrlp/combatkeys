"use client";

import { useEffect, useId, useState } from "react";
import { onAuthStateChanged, type User } from "firebase/auth";
import { firebaseAuth } from "@/features/account/firebase";
import {
  DONE,
  FAILURE,
  HINT,
  INPUT,
  LABEL,
  PRIMARY,
  SECONDARY,
  SMALL_BUTTON,
} from "@/features/account/form";
import {
  addProvider,
  changeEmail,
  methodsOf,
  removeMethod,
  retryAfterFreshSignIn,
  savePassword,
  settingsFailure,
  type Ask,
  type MethodId,
} from "@/features/account/manage";
import { PASSWORD_RULE, passwordProblem } from "@/features/account/password";
import { PasswordInput } from "@/features/account/PasswordInput";
import { linkSent, MESSAGES, SETTINGS } from "@/features/account/wording";
import { SettingsSection } from "./SettingsSection";

const ROWS: { method: MethodId; name: string; on: string; off: string }[] = [
  { method: "google.com", name: "Google", on: "connected", off: "not connected" },
  { method: "github.com", name: "GitHub", on: "connected", off: "not connected" },
  { method: "password", name: "Password", on: "set", off: "not set" },
];

interface NewPasswordProps {
  submit: string;
  onSave: (password: string) => Promise<boolean>;
  onCancel: () => void;
}

function NewPassword({ submit, onSave, onCancel }: NewPasswordProps) {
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
      <div className="grid grid-cols-2 gap-2">
        <button type="button" onClick={onCancel} className={SECONDARY}>
          Cancel
        </button>
        <button type="submit" disabled={busy} className={PRIMARY}>
          {submit}
        </button>
      </div>
    </form>
  );
}

function NewEmail({ onSend, onCancel }: { onSend: (email: string) => Promise<boolean>; onCancel: () => void }) {
  const id = useId();
  const [email, setEmail] = useState("");
  const [busy, setBusy] = useState(false);
  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={async (event) => {
        event.preventDefault();
        if (busy) return;
        setBusy(true);
        if (!(await onSend(email.trim()))) setBusy(false);
      }}
    >
      <div>
        <label htmlFor={`${id}-email`} className={LABEL}>
          new email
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
      <div className="grid grid-cols-2 gap-2">
        <button type="button" onClick={onCancel} className={SECONDARY}>
          Cancel
        </button>
        <button type="submit" disabled={busy} className={PRIMARY}>
          Send link
        </button>
      </div>
    </form>
  );
}

type Editing = "add-password" | "password" | "email" | null;

export function SignInMethods({ ask }: { ask: Ask }) {
  const id = useId();
  const [user, setUser] = useState<User | null | undefined>(undefined);
  const [methods, setMethods] = useState<MethodId[]>([]);
  const [editing, setEditing] = useState<Editing>(null);
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<{ where: Editing | "methods"; message: string } | null>(
    null,
  );
  const [done, setDone] = useState<{ where: "password" | "email"; message: string } | null>(null);

  useEffect(
    () =>
      onAuthStateChanged(firebaseAuth(), (next) => {
        setUser(next);
        setMethods(next ? methodsOf(next) : []);
      }),
    [],
  );

  if (user === undefined) return null;

  async function run(where: Editing | "methods", action: (user: User) => Promise<void>) {
    if (!user) return false;
    setBusy(true);
    setFailure(null);
    setDone(null);
    try {
      const finished = await retryAfterFreshSignIn(ask, async () => {
        await action(user);
        return true;
      });
      setMethods(methodsOf(user));
      return finished === true;
    } catch (error) {
      const message = settingsFailure(error);
      if (message) setFailure({ where, message });
      return false;
    } finally {
      setBusy(false);
    }
  }

  function failureIn(where: Editing | "methods") {
    return (
      failure?.where === where && (
        <p role="alert" className={FAILURE}>
          {failure.message}
        </p>
      )
    );
  }

  const hasPassword = methods.includes("password");

  return (
    <>
      <SettingsSection
        title="sign-in methods"
        description="The ways you can sign in. You need at least one, so the last one can't be removed."
      >
        {user ? (
          <>
            <ul className="flex flex-col gap-2">
              {ROWS.map((row) => {
                const has = methods.includes(row.method);
                const last = has && methods.length === 1;
                const cannotAdd = row.method === "password" && !user.email;
                return (
                  <li
                    key={row.method}
                    role="group"
                    aria-labelledby={`${id}-${row.method}`}
                    className="flex h-12 items-center gap-3 rounded-lg bg-raised px-4"
                  >
                    <span id={`${id}-${row.method}`} className="flex-1">
                      {row.name}
                    </span>
                    <span className="text-sm text-muted">{has ? row.on : row.off}</span>
                    <button
                      type="button"
                      disabled={busy || last || (!has && cannotAdd) || editing === "add-password"}
                      onClick={() => {
                        if (has) {
                          void run("methods", (current) => removeMethod(current, row.method));
                        } else if (row.method === "password") {
                          setEditing("add-password");
                        } else {
                          void run("methods", (current) =>
                            addProvider(current, row.method === "google.com" ? "google" : "github"),
                          );
                        }
                      }}
                      className={SMALL_BUTTON}
                    >
                      {has ? "Remove" : "Add"}
                    </button>
                  </li>
                );
              })}
            </ul>
            {failureIn("methods")}
            {editing === "add-password" && (
              <>
                <NewPassword
                  submit="Add password"
                  onCancel={() => setEditing(null)}
                  onSave={async (password) => {
                    const saved = await run("add-password", (current) =>
                      savePassword(current, password),
                    );
                    if (saved) setEditing(null);
                    return saved;
                  }}
                />
                {failureIn("add-password")}
              </>
            )}
          </>
        ) : (
          <>
            <p className="text-sm">{SETTINGS.noFirebaseUser}</p>
            <button type="button" onClick={() => void ask()} className={`${SECONDARY} px-5`}>
              Sign in again
            </button>
          </>
        )}
      </SettingsSection>
      {user && (
        <SettingsSection
          title="email"
          description="We send a link to the new address. The change happens when you open it."
        >
          <p>
            <span className="break-all">{user.email}</span>
            {user.email && !user.emailVerified && (
              <span className="whitespace-nowrap text-muted"> · not verified</span>
            )}
          </p>
          {hasPassword && editing !== "email" && (
            <button
              type="button"
              onClick={() => setEditing("email")}
              className={`${SECONDARY} self-start px-5`}
            >
              Change email
            </button>
          )}
          {hasPassword && editing === "email" && (
            <NewEmail
              onCancel={() => setEditing(null)}
              onSend={async (email) => {
                const sent = await run("email", (current) => changeEmail(current, email));
                if (sent) {
                  setEditing(null);
                  setDone({ where: "email", message: linkSent(email) });
                }
                return sent;
              }}
            />
          )}
          {failureIn("email")}
          {done?.where === "email" && (
            <p role="status" className={DONE}>
              {done.message}
            </p>
          )}
        </SettingsSection>
      )}
      {user && hasPassword && (
        <SettingsSection title="password" description={PASSWORD_RULE}>
          {editing === "password" ? (
            <NewPassword
              submit="Save password"
              onCancel={() => setEditing(null)}
              onSave={async (password) => {
                const saved = await run("password", (current) => savePassword(current, password));
                if (saved) {
                  setEditing(null);
                  setDone({ where: "password", message: SETTINGS.passwordSaved });
                }
                return saved;
              }}
            />
          ) : (
            <button
              type="button"
              onClick={() => setEditing("password")}
              className={`${SECONDARY} self-start px-5`}
            >
              Change password
            </button>
          )}
          {failureIn("password")}
          {done?.where === "password" && (
            <p role="status" className={DONE}>
              {done.message}
            </p>
          )}
        </SettingsSection>
      )}
    </>
  );
}
