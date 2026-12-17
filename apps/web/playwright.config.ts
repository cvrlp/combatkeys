import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "e2e",
  forbidOnly: !!process.env.CI,
  use: {
    baseURL: "http://localhost:3000",
  },
  projects: [
    {
      name: "desktop",
      use: { ...devices["Desktop Chrome"] },
      testIgnore: /mobile\.spec\.ts/,
    },
    {
      name: "mobile",
      use: { ...devices["Pixel 7"] },
      testMatch: /mobile\.spec\.ts/,
    },
  ],
  webServer: [
    {
      command: "go run ./cmd/server",
      cwd: "../../backend",
      url: "http://localhost:8080/readyz",
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
      env: {
        DATABASE_URL:
          process.env.DATABASE_URL ??
          "postgres://combatkeys:combatkeys@localhost:5432/combatkeys?sslmode=disable",
        FIREBASE_PROJECT_ID: process.env.FIREBASE_PROJECT_ID ?? "demo-combatkeys",
        FIREBASE_AUTH_EMULATOR_HOST: process.env.FIREBASE_AUTH_EMULATOR_HOST ?? "127.0.0.1:9099",
        TURNSTILE_SECRET: process.env.TURNSTILE_SECRET ?? "1x0000000000000000000000000000000AA",
      },
    },
    {
      command: process.env.CI ? "pnpm build && pnpm start" : "pnpm dev",
      url: "http://localhost:3000",
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
      env: {
        NEXT_PUBLIC_FIREBASE_API_KEY: process.env.NEXT_PUBLIC_FIREBASE_API_KEY ?? "demo-key",
        NEXT_PUBLIC_FIREBASE_AUTH_DOMAIN:
          process.env.NEXT_PUBLIC_FIREBASE_AUTH_DOMAIN ?? "demo-combatkeys.firebaseapp.com",
        NEXT_PUBLIC_FIREBASE_PROJECT_ID:
          process.env.NEXT_PUBLIC_FIREBASE_PROJECT_ID ?? "demo-combatkeys",
        NEXT_PUBLIC_FIREBASE_AUTH_EMULATOR:
          process.env.NEXT_PUBLIC_FIREBASE_AUTH_EMULATOR ?? "http://127.0.0.1:9099",
        NEXT_PUBLIC_TURNSTILE_SITE_KEY:
          process.env.NEXT_PUBLIC_TURNSTILE_SITE_KEY ?? "1x00000000000000000000AA",
      },
    },
    {
      command: "pnpm exec firebase emulators:start --only auth --project demo-combatkeys",
      cwd: "../..",
      url: "http://127.0.0.1:9099",
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
    },
  ],
});
