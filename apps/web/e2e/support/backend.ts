import { execFile } from "node:child_process";
import { join } from "node:path";
import { promisify } from "node:util";

export const BACKEND_DIR = join(__dirname, "../../../../backend");

export const BACKEND_ENV = {
  DATABASE_URL:
    process.env.DATABASE_URL ??
    "postgres://combatkeys:combatkeys@localhost:5432/combatkeys?sslmode=disable",
  FIREBASE_PROJECT_ID: process.env.FIREBASE_PROJECT_ID ?? "demo-combatkeys",
  FIREBASE_AUTH_EMULATOR_HOST: process.env.FIREBASE_AUTH_EMULATOR_HOST ?? "127.0.0.1:9099",
  TURNSTILE_SECRET: process.env.TURNSTILE_SECRET ?? "1x0000000000000000000000000000000AA",
  SMTP_ADDRESS: process.env.SMTP_ADDRESS ?? "127.0.0.1:1025",
  SMTP_USERNAME: process.env.SMTP_USERNAME ?? "support@example.com",
  SMTP_PASSWORD: process.env.SMTP_PASSWORD ?? "local-only",
};

async function runGo(command: string, args: string[]) {
  await promisify(execFile)("go", ["run", command, ...args], {
    cwd: BACKEND_DIR,
    env: { ...process.env, ...BACKEND_ENV },
  });
}

export async function runAdmin(...args: string[]) {
  await runGo("./cmd/admin", args);
}

export async function runTestRaces(races: number, ...names: string[]) {
  await runGo("./cmd/testraces", ["-races", String(races), ...names]);
}
