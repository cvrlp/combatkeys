import type { Client } from "openapi-fetch";
import { api, type Player } from "@/api/client";
import type { components, paths } from "@/api/schema";

export type NicknameOutcome = "saved" | "not-allowed" | "blocked" | "taken" | "failed";

const REFUSED: Partial<Record<components["schemas"]["Error"]["code"], NicknameOutcome>> = {
  invalid_nickname: "not-allowed",
  name_not_allowed: "blocked",
  name_taken: "taken",
};

export function createSession(client: Client<paths>) {
  let player: Promise<Player> | null = null;

  async function startSession(): Promise<Player> {
    const { data, response } = await client.POST("/v1/session");
    if (!data) throw new Error(`POST /v1/session failed with ${response.status}`);
    return data;
  }

  function getPlayer(): Promise<Player> {
    player ??= startSession().catch((error: unknown) => {
      player = null;
      throw error;
    });
    return player;
  }

  async function setGhostConsent(answer: boolean): Promise<Player> {
    const { data, response } = await client.PATCH("/v1/me", { body: { ghostConsent: answer } });
    if (!data) throw new Error(`PATCH /v1/me failed with ${response.status}`);
    player = Promise.resolve(data);
    return data;
  }

  async function setNickname(nickname: string): Promise<NicknameOutcome> {
    try {
      const { data, error } = await client.PATCH("/v1/me", { body: { nickname } });
      if (!data) return REFUSED[error.code] ?? "failed";
      player = Promise.resolve(data);
      return "saved";
    } catch {
      return "failed";
    }
  }

  return { getPlayer, setGhostConsent, setNickname };
}

export const { getPlayer, setGhostConsent, setNickname } = createSession(api);
