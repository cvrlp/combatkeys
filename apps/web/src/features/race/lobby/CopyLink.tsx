import { useState } from "react";
import { Button, type ButtonLook } from "@/shared/components/Button";

export function CopyLink({ link, look }: { link: string; look: ButtonLook }) {
  const [copied, setCopied] = useState<"no" | "yes" | "blocked">("no");

  async function copy() {
    try {
      await navigator.clipboard.writeText(link);
      setCopied("yes");
    } catch {
      setCopied("blocked");
    }
  }

  return (
    <>
      <Button look={look} icon="link" onClick={copy}>
        {copied === "yes" ? "Copied" : "Copy link"}
      </Button>
      {copied === "blocked" && (
        <input
          data-testid="invite-link"
          aria-label="Invite link"
          readOnly
          autoFocus
          value={link}
          onFocus={(e) => e.currentTarget.select()}
          className="order-last min-w-0 basis-full rounded-lg bg-surface px-3 py-2 text-sm ring-1 ring-line"
        />
      )}
    </>
  );
}
