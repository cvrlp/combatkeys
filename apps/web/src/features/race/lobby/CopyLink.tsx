import { useState } from "react";
import { Button } from "@/shared/components/Button";

export function CopyLink({ link }: { link: string }) {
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
      <Button look="secondary" icon="link" onClick={copy}>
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
          className="order-last min-w-0 basis-full rounded-lg bg-raised px-3 py-2 text-sm"
        />
      )}
    </>
  );
}
