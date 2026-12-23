import { expect, type Page } from "@playwright/test";

const KEY_GAP_MS = 100;

export async function typeWhileFrozen(page: Page, keys: string, frozenMs: number) {
  const frozen = page.evaluate((ms) => {
    const end = performance.now() + ms;
    while (performance.now() < end);
  }, frozenMs);
  const presses: Promise<void>[] = [];
  for (const key of keys) {
    await page.waitForTimeout(KEY_GAP_MS);
    presses.push(page.keyboard.press(key));
  }
  await Promise.all([frozen, ...presses]);
}

export function expectRealGaps(times: number[]) {
  for (let i = 1; i < times.length; i++) {
    expect(times[i] - times[i - 1]).toBeGreaterThan(KEY_GAP_MS / 2);
  }
}
