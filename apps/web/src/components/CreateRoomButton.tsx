"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { api } from "@/api/client";
import { getPlayer } from "@/player/session";
import { Icon } from "./Icon";

async function createRoom(): Promise<string | null> {
  try {
    await getPlayer();
    const { data } = await api.POST("/v1/rooms");
    return data?.code ?? null;
  } catch {
    return null;
  }
}

export function CreateRoomButton({ className }: { className?: string }) {
  const router = useRouter();
  const [creating, startCreating] = useTransition();
  const [failed, setFailed] = useState(false);

  function create() {
    setFailed(false);
    startCreating(async () => {
      const code = await createRoom();
      if (code) router.push(`/r/${code}`);
      else setFailed(true);
    });
  }

  return (
    <div className="relative">
      <button
        type="button"
        aria-label="Race a friend"
        title="Race a friend"
        disabled={creating}
        className={className}
        onClick={(e) => {
          e.currentTarget.blur();
          create();
        }}
      >
        <Icon name="people" className="size-5" />
      </button>
      {failed && (
        <p role="alert" className="absolute top-full right-0 mt-1 text-sm whitespace-nowrap text-error">
          Couldn&apos;t create a room.
        </p>
      )}
    </div>
  );
}
