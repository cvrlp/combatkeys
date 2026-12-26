import { FirebaseError } from "firebase/app";
import {
  EmailAuthProvider,
  GithubAuthProvider,
  GoogleAuthProvider,
  linkWithCredential,
  linkWithPopup,
  reauthenticateWithCredential,
  reauthenticateWithPopup,
  signInWithEmailAndPassword,
  signInWithPopup,
  unlink,
  updatePassword,
  type User,
} from "firebase/auth";
import { api } from "@/shared/api/client";
import { knownPlayer } from "@/shared/player/session";
import { Refused } from "./emails";
import { bearer, firebaseAuth } from "./firebase";
import { leaveAccount, signOutOfFirebase, startSession } from "./signIn";
import { MESSAGES, SETTINGS } from "./wording";

export type Provider = "google" | "github";
export type MethodId = "google.com" | "github.com" | "password";
export type FreshSignIn = { provider: Provider } | { email: string; password: string };
export type Ask = () => Promise<boolean>;

export const PROVIDER_IDS: Record<Provider, MethodId> = {
  google: "google.com",
  github: "github.com",
};

const KNOWN_METHODS: readonly string[] = ["google.com", "github.com", "password"];

const FAILURES: Record<string, string | null> = {
  "auth/popup-closed-by-user": null,
  "auth/cancelled-popup-request": null,
  "auth/provider-already-linked": null,
  "auth/invalid-credential": MESSAGES.wrongSignIn,
  "auth/wrong-password": MESSAGES.wrongSignIn,
  "auth/user-not-found": MESSAGES.wrongSignIn,
  "auth/user-mismatch": SETTINGS.otherAccount,
  "auth/credential-already-in-use": SETTINGS.otherAccount,
  "auth/account-exists-with-different-credential": SETTINGS.otherAccount,
  "auth/email-already-in-use": MESSAGES.emailTaken,
  "auth/requires-recent-login": SETTINGS.signInAgain,
  "auth/user-disabled": MESSAGES.banned,
  email_taken: MESSAGES.emailTaken,
  invalid_email: MESSAGES.notAnEmail,
  too_many_requests: MESSAGES.tooManyEmails,
  wrong_account: SETTINGS.otherAccount,
  account_banned: MESSAGES.banned,
};

function providerFor(provider: Provider) {
  return provider === "google" ? new GoogleAuthProvider() : new GithubAuthProvider();
}

export async function firebaseUser(): Promise<User | null> {
  const auth = firebaseAuth();
  await auth.authStateReady();
  return auth.currentUser;
}

export function methodsOf(user: User): MethodId[] {
  return user.providerData
    .map((method) => method.providerId)
    .filter((id): id is MethodId => KNOWN_METHODS.includes(id));
}

function codeOf(error: unknown): string | null {
  return error instanceof FirebaseError || error instanceof Refused ? error.code : null;
}

export function settingsFailure(error: unknown): string | null {
  const code = codeOf(error);
  return code !== null && Object.hasOwn(FAILURES, code) ? FAILURES[code] : SETTINGS.saveFailed;
}

export async function retryAfterFreshSignIn<T>(ask: Ask, action: () => Promise<T>): Promise<T | null> {
  try {
    return await action();
  } catch (error) {
    const code = codeOf(error);
    if (code !== "auth/requires-recent-login" && code !== "sign_in_too_old") throw error;
    if (!(await ask())) return null;
    return action();
  }
}

export async function addProvider(user: User, provider: Provider): Promise<void> {
  await linkWithPopup(user, providerFor(provider));
}

export async function removeMethod(user: User, method: MethodId): Promise<void> {
  await unlink(user, method);
}

export async function savePassword(user: User, password: string): Promise<void> {
  if (methodsOf(user).includes("password")) {
    await updatePassword(user, password);
    return;
  }
  if (!user.email) throw new Error("the Firebase user has no email");
  await linkWithCredential(user, EmailAuthProvider.credential(user.email, password));
}

export async function reauthenticate(user: User, how: FreshSignIn): Promise<void> {
  if ("provider" in how) {
    await reauthenticateWithPopup(user, providerFor(how.provider));
    return;
  }
  await reauthenticateWithCredential(user, EmailAuthProvider.credential(how.email, how.password));
}

export async function signInAgain(how: FreshSignIn, playerId: string): Promise<boolean> {
  const auth = firebaseAuth();
  const { user } =
    "provider" in how
      ? await signInWithPopup(auth, providerFor(how.provider))
      : await signInWithEmailAndPassword(auth, how.email, how.password);
  const outcome = await startSession(user);
  if (outcome.kind !== "signed-in") {
    await signOutOfFirebase().catch(() => {});
    throw new Error("this sign-in has no account");
  }
  return knownPlayer()?.id === playerId;
}

type Ending = "/v1/me/sign-out-everywhere" | "/v1/me";

async function endAccount(path: Ending): Promise<string | null> {
  const user = await firebaseUser();
  if (!user) return SETTINGS.signInAgain;
  const headers = await bearer(user);
  const { error, response } =
    path === "/v1/me"
      ? await api.DELETE("/v1/me", { headers })
      : await api.POST("/v1/me/sign-out-everywhere", { headers });
  if (response.ok) {
    await leaveAccount();
    return null;
  }
  if (error?.code === "sign_in_too_old") return SETTINGS.signInAgain;
  if (error?.code === "wrong_account") return SETTINGS.otherAccount;
  if (error?.code === "account_banned") return MESSAGES.banned;
  return SETTINGS.saveFailed;
}

export function signOutEverywhere(): Promise<string | null> {
  return endAccount("/v1/me/sign-out-everywhere");
}

export function deleteAccount(): Promise<string | null> {
  return endAccount("/v1/me");
}
