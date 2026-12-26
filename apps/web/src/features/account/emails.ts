import { FirebaseError } from "firebase/app";
import {
  sendEmailVerification,
  sendPasswordResetEmail,
  verifyBeforeUpdateEmail,
  type User,
} from "firebase/auth";
import { api, type ApiError } from "@/shared/api/client";
import { bearer, firebaseAuth } from "./firebase";

export class Refused extends Error {
  readonly code: ApiError["code"];

  constructor(code: ApiError["code"]) {
    super(`the server answered ${code}`);
    this.code = code;
  }
}

async function send(
  ours: Promise<{ error?: ApiError; response: Response }>,
  letFirebaseSend: () => Promise<void>,
): Promise<void> {
  const answer = await ours.catch(() => null);
  if (answer?.response.ok) return;
  if (answer?.error && answer.response.status < 500) throw new Refused(answer.error.code);
  await letFirebaseSend();
}

export async function sendVerification(user: User): Promise<void> {
  const headers = await bearer(user);
  await send(api.POST("/v1/me/verification-email", { headers }), () => sendEmailVerification(user));
}

export async function changeEmail(user: User, email: string): Promise<void> {
  const headers = await bearer(user);
  await send(api.POST("/v1/me/email-change", { headers, body: { email } }), () =>
    verifyBeforeUpdateEmail(user, email),
  );
}

export async function sendPasswordReset(email: string, captchaToken: string): Promise<void> {
  await send(api.POST("/v1/password-reset", { body: { email, captchaToken } }), async () => {
    try {
      await sendPasswordResetEmail(firebaseAuth(), email);
    } catch (error) {
      const unknownEmail =
        error instanceof FirebaseError &&
        (error.code === "auth/user-not-found" || error.code === "auth/invalid-email");
      if (!unknownEmail) throw error;
    }
  });
}
