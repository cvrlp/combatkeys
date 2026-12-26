"use client";

import { useEffect, useId, useRef, useState, type FocusEvent, type PointerEvent } from "react";
import type { RaceTitle } from "@/shared/api/client";
import { Icon } from "@/shared/components/Icon";
import { SmallRankKey } from "./RankKey";
import { LADDER, PLACEMENT_RACES, START_RATING, TITLES, ratingsOf } from "./titles";

const HIGHEST_FIRST = LADDER.map(({ title }) => title).reverse();

const STEPS = [
  "Create an account.",
  `Do ${PLACEMENT_RACES} quick races against other accounts.`,
  "Your rank shows. Beat others to climb.",
];

const LABEL = "text-xs text-muted";

interface RankInfoProps {
  title?: RaceTitle | null;
  mine?: boolean;
}

export function RankInfo({ title = null, mine = false }: RankInfoProps) {
  const [hovered, setHovered] = useState(false);
  const [pinned, setPinned] = useState(false);
  const area = useRef<HTMLDivElement>(null);
  const box = useRef<HTMLDivElement>(null);
  const boxId = useId();
  const open = hovered || pinned;

  useEffect(() => {
    if (!open) return;
    function close() {
      setHovered(false);
      setPinned(false);
    }
    function closeOnEscape(event: KeyboardEvent) {
      if (event.key === "Escape") close();
    }
    function closeFromOutside(event: Event) {
      if (event.target instanceof Node && !area.current?.contains(event.target)) close();
    }
    document.addEventListener("keydown", closeOnEscape);
    document.addEventListener("pointerdown", closeFromOutside);
    return () => {
      document.removeEventListener("keydown", closeOnEscape);
      document.removeEventListener("pointerdown", closeFromOutside);
    };
  }, [open]);

  useEffect(() => {
    if (!pinned) return;
    const still = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    box.current?.scrollIntoView({ block: "nearest", behavior: still ? "auto" : "smooth" });
  }, [pinned]);

  function hover(event: PointerEvent, over: boolean) {
    if (event.pointerType === "mouse") setHovered(over);
  }

  function closeWhenFocusLeaves(event: FocusEvent) {
    if (event.relatedTarget && !event.currentTarget.contains(event.relatedTarget)) setPinned(false);
  }

  return (
    <div
      ref={area}
      onPointerEnter={(event) => hover(event, true)}
      onPointerLeave={(event) => hover(event, false)}
      onBlur={closeWhenFocusLeaves}
      className="-my-1 inline-block"
    >
      <button
        type="button"
        aria-expanded={open}
        aria-controls={open ? boxId : undefined}
        onClick={() => setPinned(!pinned)}
        className={`inline-flex cursor-pointer items-center gap-1.5 py-1 text-sm whitespace-nowrap underline-offset-4 outline-none transition-colors focus-visible:underline ${open ? "text-accent" : "text-muted"}`}
      >
        all ranks
        <Icon name="info" />
      </button>
      {open && (
        <div
          ref={box}
          id={boxId}
          className="absolute inset-x-0 top-full z-20 pt-2 pb-4 sm:right-auto sm:-mt-1"
        >
          <div
            data-testid="rank-info"
            className="grid gap-4 rounded-xl border border-line bg-raised p-4 text-left text-sm text-fg sm:w-md lg:w-2xl lg:grid-cols-2 lg:gap-6"
          >
            <div>
              <p className={`mb-1 px-2 ${LABEL}`}>ranks, by race rating</p>
              <ul>
                {HIGHEST_FIRST.map((rank) => (
                  <RankRow key={rank} title={rank} current={rank === title} mine={mine} />
                ))}
              </ul>
            </div>
            <div className="border-t border-line px-2 pt-3 lg:border-t-0 lg:border-l lg:pt-0 lg:pl-6">
              <p className={`mb-2 ${LABEL}`}>how to get one</p>
              <ol className="list-decimal space-y-1.5 pl-4 marker:text-accent">
                {STEPS.map((step) => (
                  <li key={step}>{step}</li>
                ))}
              </ol>
              <p className={`mt-3 leading-normal ${LABEL}`}>
                Everyone starts at {START_RATING}. Beating a stronger player gives more. Ghosts,
                guests and friend races don&apos;t count.
              </p>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

function RankRow({ title, current, mine }: { title: RaceTitle; current: boolean; mine: boolean }) {
  return (
    <li
      aria-current={current || undefined}
      className={`flex items-center gap-2.5 rounded-lg px-2 py-1.5 ${current ? "bg-surface" : ""}`}
    >
      <SmallRankKey title={title} className="size-6" />
      <span className={title === "god_of_typing" ? "text-accent" : ""}>{TITLES[title]}</span>
      {current && mine && <span className="text-muted">(you)</span>}
      <span className="ml-auto text-muted tabular-nums">{ratingsOf(title)}</span>
    </li>
  );
}
