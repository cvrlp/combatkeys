"use client";

import { CopyLink } from "@/features/race/lobby/CopyLink";
import { RoomAddress } from "@/features/race/lobby/RoomAddress";

export function PhoneInvite({ host, code }: { host: string | null; code: string }) {
  return (
    <>
      <p className="text-lg wrap-anywhere">
        {host ? (
          <>
            <span className="text-accent">{host}</span> invited you to a race.
          </>
        ) : (
          "Races need a real keyboard."
        )}
      </p>
      <p className="text-sm leading-normal text-muted">
        {host
          ? "You need a real keyboard to type, so open this address on a computer:"
          : "Open this address on a computer:"}
      </p>
      <p className="rounded-lg bg-raised px-2 py-3 wrap-anywhere">
        <RoomAddress code={code} />
      </p>
      <div className="flex flex-wrap justify-center gap-3">
        <CopyLink look="primary" link={`${window.location.origin}/room/${code}`} />
      </div>
    </>
  );
}
