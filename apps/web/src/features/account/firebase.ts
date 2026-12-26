import { getApps, initializeApp } from "firebase/app";
import { connectAuthEmulator, getAuth, type Auth, type User } from "firebase/auth";

let auth: Auth | undefined;

export function firebaseAuth(): Auth {
  if (typeof window === "undefined") throw new Error("Firebase Auth runs only in the browser");
  if (!auth) {
    const app =
      getApps()[0] ??
      initializeApp({
        apiKey: process.env.NEXT_PUBLIC_FIREBASE_API_KEY,
        authDomain: process.env.NEXT_PUBLIC_FIREBASE_AUTH_DOMAIN,
        projectId: process.env.NEXT_PUBLIC_FIREBASE_PROJECT_ID,
      });
    auth = getAuth(app);
    const emulator = process.env.NEXT_PUBLIC_FIREBASE_AUTH_EMULATOR;
    if (emulator && !auth.emulatorConfig) {
      connectAuthEmulator(auth, emulator, { disableWarnings: true });
    }
  }
  return auth;
}

export async function bearer(user: User) {
  return { Authorization: `Bearer ${await user.getIdToken()}` };
}
