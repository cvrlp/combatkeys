import type { Client } from "openapi-fetch";
import type { components, paths } from "@/shared/api/schema";
import { api, type Player } from "@/shared/api/client";

export type NicknameOutcome = "saved" | "not-allowed" | "blocked" | "taken" | "failed";

const REFUSED: Partial<Record<components["schemas"]["Error"]["code"], NicknameOutcome>> = {
  invalid_nickname: "not-allowed",
  invalid_username: "not-allowed",
  name_not_allowed: "blocked",
  name_taken: "taken",
};

export function createSession(client: Client<paths>) {
  let player: Promise<Player> | null = null;
  let known: Player | null | undefined;
  let era = 0;
  const listeners = new Set<() => void>();

  function remember(next: Player | null) {
    known = next;
    for (const listener of listeners) listener();
  }

  function keep(next: Player): Player {
    player = Promise.resolve(next);
    remember(next);
    return next;
  }

  async function startSession(): Promise<Player> {
    const { data, response } = await client.POST("/v1/session");
    if (!data) throw new Error(`POST /v1/session failed with ${response.status}`);
    return data;
  }

  function getPlayer(): Promise<Player> {
    if (!player) {
      const started: Promise<Player> = startSession().then(
        (data) => {
          if (player === started) remember(data);
          return data;
        },
        (error: unknown) => {
          if (player === started) player = null;
          throw error;
        },
      );
      player = started;
    }
    return player;
  }

  function pendingPlayer(): Promise<Player | null> | null {
    return player && player.catch(() => null);
  }

  async function checkPlayer(): Promise<Player | null> {
    const before = pendingPlayer();
    if (before) return before;
    const asked = era;
    const { data } = await client.GET("/v1/me");
    const meanwhile = pendingPlayer();
    if (meanwhile) return meanwhile;
    if (asked !== era) return null;
    if (data) return keep(data);
    remember(null);
    return null;
  }

  function setPlayer(next: Player) {
    keep(next);
  }

  function forgetPlayer() {
    era += 1;
    player = null;
    remember(null);
  }

  function knownPlayer(): Player | null | undefined {
    return known;
  }

  function subscribe(listener: () => void): () => void {
    listeners.add(listener);
    return () => listeners.delete(listener);
  }

  async function setGhostConsent(answer: boolean): Promise<Player> {
    const { data, response } = await client.PATCH("/v1/me", { body: { ghostConsent: answer } });
    if (!data) throw new Error(`PATCH /v1/me failed with ${response.status}`);
    return keep(data);
  }

  async function setNickname(nickname: string): Promise<NicknameOutcome> {
    try {
      const { data, error } = await client.PATCH("/v1/me", { body: { nickname } });
      if (!data) return REFUSED[error.code] ?? "failed";
      keep(data);
      return "saved";
    } catch {
      return "failed";
    }
  }

  return {
    getPlayer,
    checkPlayer,
    setPlayer,
    forgetPlayer,
    knownPlayer,
    subscribe,
    setGhostConsent,
    setNickname,
  };
}

export const {
  getPlayer,
  checkPlayer,
  setPlayer,
  forgetPlayer,
  knownPlayer,
  subscribe,
  setGhostConsent,
  setNickname,
} = createSession(api);
