import type { RaceOutcome } from "@/features/race/connection/raceState";
import type { Placing } from "@/features/race/gen/combatkeys/race/v1/race_pb";
import { raceNote } from "./celebration";
import { RatingPanel } from "./RatingPanel";

interface RaceOutcomeViewProps {
  placing: Placing;
  outcome: RaceOutcome;
}

export function RaceOutcomeView({ placing, outcome: { change, past } }: RaceOutcomeViewProps) {
  const note = raceNote(placing, past);
  if (change) return <RatingPanel change={change} note={note} />;
  return note && <p className="px-2 text-accent motion-safe:animate-rise sm:px-4">{note}</p>;
}
