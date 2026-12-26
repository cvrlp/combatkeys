import { FirebaseError } from "firebase/app";
import {
  ActionCodeOperation,
  applyActionCode,
  checkActionCode,
  confirmPasswordReset,
} from "firebase/auth";
import { firebaseAuth } from "@/features/account/firebase";
import { PASSWORD_RULE } from "@/features/account/password";
import { SETTINGS } from "@/features/account/wording";

const MODES = ["verifyEmail", "resetPassword", "verifyAndChangeEmail"] as const;

export type LinkMode = (typeof MODES)[number];

export interface EmailLink {
  mode: LinkMode;
  code: string;
}

export type LinkView =
  | { kind: "confirmed"; email: string }
  | { kind: "changed"; email: string }
  | { kind: "new-password"; email: string; code: string }
  | { kind: "password-saved" }
  | { kind: "dead"; mode: LinkMode | null }
  | { kind: "unreachable" };

const DEAD_CODES = new Set([
  "auth/invalid-action-code",
  "auth/expired-action-code",
  "auth/user-not-found",
  "auth/user-disabled",
  "auth/email-already-in-use",
]);

const WEAK_CODES = new Set(["auth/weak-password", "auth/password-does-not-meet-requirements"]);

export function readEmailLink(search: string): EmailLink | null {
  const params = new URLSearchParams(search);
  const mode = MODES.find((known) => known === params.get("mode"));
  const code = params.get("oobCode");
  return mode && code ? { mode, code } : null;
}

function isDead(error: unknown): boolean {
  return error instanceof FirebaseError && DEAD_CODES.has(error.code);
}

export async function openEmailLink(search: string): Promise<LinkView> {
  const link = readEmailLink(search);
  if (!link) return { kind: "dead", mode: null };
  const auth = firebaseAuth();
  try {
    const { operation, data } = await checkActionCode(auth, link.code);
    const email = data.email ?? "";
    switch (operation) {
      case ActionCodeOperation.PASSWORD_RESET:
        return { kind: "new-password", email, code: link.code };
      case ActionCodeOperation.VERIFY_EMAIL:
        await applyActionCode(auth, link.code);
        return { kind: "confirmed", email };
      case ActionCodeOperation.VERIFY_AND_CHANGE_EMAIL:
        await applyActionCode(auth, link.code);
        return { kind: "changed", email };
      default:
        return { kind: "dead", mode: link.mode };
    }
  } catch (error) {
    return isDead(error) ? { kind: "dead", mode: link.mode } : { kind: "unreachable" };
  }
}

export async function saveNewPassword(
  code: string,
  password: string,
): Promise<LinkView | { kind: "refused"; message: string }> {
  try {
    await confirmPasswordReset(firebaseAuth(), code, password);
    return { kind: "password-saved" };
  } catch (error) {
    if (isDead(error)) return { kind: "dead", mode: "resetPassword" };
    const weak = error instanceof FirebaseError && WEAK_CODES.has(error.code);
    return { kind: "refused", message: weak ? PASSWORD_RULE : SETTINGS.saveFailed };
  }
}
