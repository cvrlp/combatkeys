import type { RaceTitle } from "@/api/client";
import {
  RacePhase,
  RaceTitle as SentTitle,
  type Countdown,
  type ErrorCode,
  type Member,
  type Placing,
  type ServerMessage,
} from "./gen/combatkeys/race/v1/race_pb";

export interface RaceMember {
  playerId: string;
  nickname: string;
}

export interface Rank {
  title: RaceTitle;
  rating: number;
}

export interface RoomMember extends RaceMember {
  rank: Rank | null;
}

export interface Racer extends RaceMember {
  ghostWpm: number | null;
  correctLength: number;
  finish: { durationMs: number; wpm: number; accuracy: number } | null;
}

export interface Race {
  id: string;
  textId: string;
  text: string;
  startAt: number;
  racers: Racer[];
}

export interface RaceView {
  code: string;
  phase: RacePhase;
  hostId: string;
  members: RoomMember[];
  startsAt: number | null;
  raceId: string;
  race: Race | null;
  results: Placing[] | null;
  error: { code: ErrorCode; message: string } | null;
}

export const initialRaceView: RaceView = {
  code: "",
  phase: RacePhase.UNSPECIFIED,
  hostId: "",
  members: [],
  startsAt: null,
  raceId: "",
  race: null,
  results: null,
  error: null,
};

const TITLE_OF: Record<SentTitle, RaceTitle | null> = {
  [SentTitle.UNSPECIFIED]: null,
  [SentTitle.KEYSTARTER]: "keystarter",
  [SentTitle.TYPIST]: "typist",
  [SentTitle.WORDSMITH]: "wordsmith",
  [SentTitle.TYPEMASTER]: "typemaster",
  [SentTitle.GOD_OF_TYPING]: "god_of_typing",
};

export function reduceRace(view: RaceView, { body }: ServerMessage): RaceView {
  switch (body.case) {
    case "roomState": {
      const { code, phase, hostPlayerId, members, startsAt, raceId } = body.value;
      const sameRace = raceId === view.raceId;
      return {
        ...view,
        ...(!sameRace && { raceId, race: null, results: null, error: null }),
        code,
        phase,
        hostId: hostPlayerId,
        members: members.map(toRoomMember),
        startsAt: Number(startsAt) || null,
      };
    }
    case "countdown":
      return {
        ...view,
        raceId: body.value.raceId,
        race: startRace(body.value, view.members),
        results: null,
        error: null,
      };
    case "raceResumed": {
      const { race, racers } = body.value;
      return !race || race.raceId === view.race?.id
        ? view
        : { ...view, race: startRace(race, racers) };
    }
    case "progress": {
      const lengths = new Map(body.value.players.map((p) => [p.playerId, p.correctLength]));
      return updateRacers(view, body.value.raceId, (racer) => ({
        ...racer,
        correctLength: lengths.get(racer.playerId) ?? racer.correctLength,
      }));
    }
    case "playerFinished": {
      const { raceId, playerId, durationMs, wpm, accuracy } = body.value;
      return updateRacers(view, raceId, (racer, race) =>
        racer.playerId === playerId
          ? { ...racer, correctLength: race.text.length, finish: { durationMs, wpm, accuracy } }
          : racer,
      );
    }
    case "raceResults":
      return { ...view, results: body.value.placings };
    case "error":
      return { ...view, error: { code: body.value.code, message: body.value.message } };
    default:
      return view;
  }
}

function toRoomMember({ playerId, nickname, title: sent, rating }: Member): RoomMember {
  const title = TITLE_OF[sent] ?? null;
  return { playerId, nickname, rank: title && { title, rating } };
}

function startRace(countdown: Countdown, members: readonly RaceMember[]): Race {
  const { ghosts } = countdown;
  const nicknames = new Map([...members, ...ghosts].map((m) => [m.playerId, m.nickname]));
  const ghostWpms = new Map(ghosts.map((ghost) => [ghost.playerId, ghost.ghostWpm]));
  return {
    id: countdown.raceId,
    textId: countdown.textId,
    text: countdown.text,
    startAt: Number(countdown.startAt),
    racers: countdown.participantIds.map((playerId) => ({
      playerId,
      nickname: nicknames.get(playerId) ?? "",
      ghostWpm: ghostWpms.get(playerId) ?? null,
      correctLength: 0,
      finish: null,
    })),
  };
}

function updateRacers(
  view: RaceView,
  raceId: string,
  update: (racer: Racer, race: Race) => Racer,
): RaceView {
  const { race } = view;
  if (race?.id !== raceId) return view;
  return { ...view, race: { ...race, racers: race.racers.map((racer) => update(racer, race)) } };
}
