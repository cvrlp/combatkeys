"use client";

import { useRouter } from "next/navigation";
import { useTransition } from "react";
import { newRoom } from "@/features/race/newRoom";
import { Icon } from "@/shared/components/Icon";

export function CreateRoomButton({ className }: { className?: string }) {
  const router = useRouter();
  const [creating, startCreating] = useTransition();

  function create() {
    startCreating(async () => {
      const room = await newRoom();
      router.push("code" in room ? `/room/${room.code}` : "/race/friend");
    });
  }

  return (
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
  );
}
