import type { Client } from "openapi-fetch";
import { api, type Player } from "@/api/client";
import type { paths } from "@/api/schema";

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

  return { getPlayer, setGhostConsent };
}

export const { getPlayer, setGhostConsent } = createSession(api);
