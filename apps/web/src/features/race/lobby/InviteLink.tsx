import type { ButtonLook } from "@/shared/components/Button";
import { CopyLink } from "./CopyLink";
import { RoomAddress } from "./RoomAddress";

export function InviteLink({ code, look }: { code: string; look: ButtonLook }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-4 rounded-xl bg-stripe py-4 pr-5 pl-6">
      <div className="min-w-0">
        <p className="text-xs text-muted">invite link</p>
        <p className="mt-0.5 wrap-anywhere sm:text-xl">
          <RoomAddress code={code} />
        </p>
      </div>
      <CopyLink link={`${window.location.origin}/room/${code}`} look={look} />
    </div>
  );
}
