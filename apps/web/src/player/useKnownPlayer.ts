import { useSyncExternalStore } from "react";
import type { Player } from "@/api/client";
import { knownPlayer, subscribe } from "./session";

function notKnownYet(): undefined {
  return undefined;
}

export function useKnownPlayer(): Player | null | undefined {
  return useSyncExternalStore(subscribe, knownPlayer, notKnownYet);
}
