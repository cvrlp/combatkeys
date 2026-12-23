import { FirebaseError } from "firebase/app";
import {
  GithubAuthProvider,
  GoogleAuthProvider,
  createUserWithEmailAndPassword,
  deleteUser,
  sendEmailVerification,
  sendPasswordResetEmail,
  signInWithEmailAndPassword,
  signInWithPopup,
  signOut as signOutOfAuth,
  type User,
} from "firebase/auth";
import type { components } from "@/shared/api/schema";
import { api, type Result } from "@/shared/api/client";
import { forgetPlayer, getPlayer, setPlayer } from "@/shared/player/session";
import { firebaseAuth } from "./firebase";
import { MESSAGES, USERNAME_RULE } from "./wording";

export type SignInOutcome =
  | { kind: "signed-in"; guestResult: Result | null }
  | { kind: "needs-username" }
  | { kind: "cancelled" }
  | { kind: "error"; message: string };

type Attempt = SignInOutcome | { kind: "refused"; message: string };

const FIREBASE_MESSAGES: Record<string, string | null> = {
  "auth/invalid-credential": MESSAGES.wrongSignIn,
  "auth/wrong-password": MESSAGES.wrongSignIn,
  "auth/user-not-found": MESSAGES.wrongSignIn,
  "auth/account-exists-with-different-credential": MESSAGES.otherMethod,
  "auth/email-already-in-use": MESSAGES.emailTaken,
  "auth/user-disabled": MESSAGES.banned,
  "auth/popup-closed-by-user": null,
  "auth/cancelled-popup-request": null,
};

const ACCOUNT_REFUSALS: Partial<Record<components["schemas"]["Error"]["code"], string>> = {
  name_taken: MESSAGES.nameTaken,
  name_not_allowed: MESSAGES.nameBlocked,
  invalid_username: USERNAME_RULE,
  captcha_failed: MESSAGES.captchaFailed,
};

function failure(error: unknown): SignInOutcome {
  if (error instanceof FirebaseError && Object.hasOwn(FIREBASE_MESSAGES, error.code)) {
    const message = FIREBASE_MESSAGES[error.code];
    return message === null ? { kind: "cancelled" } : { kind: "error", message };
  }
  return { kind: "error", message: MESSAGES.failed };
}

export async function bearer(user: User) {
  return { Authorization: `Bearer ${await user.getIdToken()}` };
}

export async function startSession(user: User): Promise<SignInOutcome> {
  const { data, error } = await api.POST("/v1/sign-in", { headers: await bearer(user) });
  if (data) {
    setPlayer(data.player);
    return { kind: "signed-in", guestResult: data.guestResult };
  }
  if (error.code === "no_account") return { kind: "needs-username" };
  if (error.code === "account_banned") return { kind: "error", message: MESSAGES.banned };
  return { kind: "error", message: MESSAGES.failed };
}

async function createAccount(user: User, username: string, captchaToken: string): Promise<Attempt> {
  await getPlayer();
  const { data, error, response } = await api.POST("/v1/account", {
    headers: await bearer(user),
    body: { username, captchaToken },
  });
  if (data) {
    setPlayer(data);
    if (!user.emailVerified && user.providerData.some((p) => p.providerId === "password")) {
      sendEmailVerification(user).catch(() => {});
    }
    return { kind: "signed-in", guestResult: null };
  }
  if (error.code === "account_exists") return startSession(user);
  if (error.code === "account_banned") return { kind: "error", message: MESSAGES.banned };
  if (response.status >= 500) return { kind: "error", message: MESSAGES.failed };
  return { kind: "refused", message: ACCOUNT_REFUSALS[error.code] ?? MESSAGES.failed };
}

function unknownFailure(): Attempt {
  return { kind: "error", message: MESSAGES.failed };
}

export async function signInWithEmail(email: string, password: string): Promise<SignInOutcome> {
  try {
    const { user } = await signInWithEmailAndPassword(firebaseAuth(), email, password);
    return await startSession(user);
  } catch (error) {
    return failure(error);
  }
}

export async function signInWithProvider(provider: "google" | "github"): Promise<SignInOutcome> {
  const chosen = provider === "google" ? new GoogleAuthProvider() : new GithubAuthProvider();
  try {
    const { user } = await signInWithPopup(firebaseAuth(), chosen);
    return await startSession(user);
  } catch (error) {
    return failure(error);
  }
}

export async function register(form: {
  username: string;
  email: string;
  password: string;
  captchaToken: string;
}): Promise<SignInOutcome> {
  const auth = firebaseAuth();
  let user: User;
  try {
    ({ user } = await createUserWithEmailAndPassword(auth, form.email, form.password));
  } catch (error) {
    return failure(error);
  }
  const attempt = await createAccount(user, form.username, form.captchaToken).catch(unknownFailure);
  if (attempt.kind === "refused") {
    await deleteUser(user).catch(() => signOutOfAuth(auth));
    return { kind: "error", message: attempt.message };
  }
  if (attempt.kind === "error") await signOutOfAuth(auth).catch(() => {});
  return attempt;
}

export async function finishSignUp(username: string, captchaToken: string): Promise<SignInOutcome> {
  const user = firebaseAuth().currentUser;
  if (!user) return { kind: "error", message: MESSAGES.failed };
  const attempt = await createAccount(user, username, captchaToken).catch(unknownFailure);
  return attempt.kind === "refused" ? { kind: "error", message: attempt.message } : attempt;
}

export async function cancelSignUp(): Promise<void> {
  const auth = firebaseAuth();
  const user = auth.currentUser;
  if (user) await deleteUser(user).catch(() => {});
  await signOutOfAuth(auth).catch(() => {});
}

export async function signOutOfFirebase(): Promise<void> {
  const auth = firebaseAuth();
  await auth.authStateReady();
  if (auth.currentUser) await signOutOfAuth(auth);
}

export async function leaveAccount(): Promise<void> {
  await signOutOfFirebase().catch(() => {});
  forgetPlayer();
  await getPlayer().catch(() => {});
}

export async function signOut(): Promise<void> {
  const { response } = await api.POST("/v1/sign-out");
  if (!response.ok) throw new Error(`POST /v1/sign-out failed with ${response.status}`);
  await leaveAccount();
}

export async function settleGuestResult(keep: boolean): Promise<void> {
  const { response } = await api.POST("/v1/me/guest-result", { body: { keep } });
  if (!response.ok && response.status !== 404) {
    throw new Error(`POST /v1/me/guest-result failed with ${response.status}`);
  }
}

export async function sendPasswordReset(email: string): Promise<void> {
  try {
    await sendPasswordResetEmail(firebaseAuth(), email);
  } catch (error) {
    const unknownEmail =
      error instanceof FirebaseError &&
      (error.code === "auth/user-not-found" || error.code === "auth/invalid-email");
    if (!unknownEmail) throw error;
  }
}
