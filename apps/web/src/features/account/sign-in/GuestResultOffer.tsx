"use client";

import { useId, useState } from "react";
import { FAILURE, PRIMARY, SECONDARY } from "@/features/account/form";
import { testName } from "@/features/account/offer";
import { settleGuestResult } from "@/features/account/signIn";
import type { Result } from "@/shared/api/client";
import { Readout } from "@/shared/components/Readout";

interface GuestResultOfferProps {
  name: string;
  result: Result;
  taken: string;
  onDone: () => void;
}

export function GuestResultOffer({ name, result, taken, onDone }: GuestResultOfferProps) {
  const id = useId();
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);

  async function choose(keep: boolean) {
    setBusy(true);
    setFailed(false);
    try {
      await settleGuestResult(keep);
      onDone();
    } catch {
      setBusy(false);
      setFailed(true);
    }
  }

  return (
    <section
      aria-labelledby={`${id}-heading`}
      data-testid="guest-result-offer"
      className="mx-auto flex w-full max-w-110 flex-col gap-6"
    >
      <h1 id={`${id}-heading`} className="text-sm text-muted">
        signed in as <span className="text-fg">{name}</span>
      </h1>
      <p className="text-lg leading-snug text-fg">
        Save your last result from before you signed in?
      </p>
      <dl className="grid grid-cols-4 gap-4">
        <Readout label="wpm" value={Math.round(result.wpm)} testId="offer-wpm" />
        <Readout label="accuracy" value={`${Math.floor(result.accuracy * 100)}%`} />
        <div>
          <dt className="text-xs text-muted">test</dt>
          <dd className="mt-2 text-lg text-fg">{testName(result)}</dd>
        </div>
        <div>
          <dt className="text-xs text-muted">taken</dt>
          <dd className="mt-2 text-lg text-fg">{taken}</dd>
        </div>
      </dl>
      <div>
        <div className="grid grid-cols-2 gap-2">
          <button
            type="button"
            disabled={busy}
            onClick={() => void choose(false)}
            className={SECONDARY}
          >
            Discard
          </button>
          <button
            type="button"
            disabled={busy}
            onClick={() => void choose(true)}
            className={PRIMARY}
          >
            Save
          </button>
        </div>
        {failed && (
          <p role="alert" className={FAILURE}>
            Couldn&apos;t save your result. Try again.
          </p>
        )}
      </div>
    </section>
  );
}
