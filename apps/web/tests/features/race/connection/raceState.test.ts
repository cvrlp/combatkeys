import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { describe, expect, it } from "vitest";
import {
  ErrorCode,
  RacePhase,
  RaceTitle,
  ServerMessageSchema,
} from "@/features/race/gen/combatkeys/race/v1/race_pb";
import {
  initialRaceView,
  newRoomView,
  reduceRace,
  type RaceView,
} from "@/features/race/connection/raceState";

type ServerBody = MessageInitShape<typeof ServerMessageSchema>["body"];

function progress(raceId: string, ...players: [id: string, length: number][]): ServerBody {
  return {
    case: "progress",
    value: {
      raceId,
      players: players.map(([playerId, correctLength]) => ({ playerId, correctLength })),
    },
  };
}

function after(view: RaceView, ...bodies: ServerBody[]): RaceView {
  return bodies.reduce((v, body) => reduceRace(v, create(ServerMessageSchema, { body })), view);
}

describe("newRoomView", () => {
  it.each([
    { kind: "guest" as const, guest: true },
    { kind: "user" as const, guest: false },
  ])("shows a $kind who just made a room as its host, alone in it", ({ kind, guest }) => {
    const view = newRoomView("K7M2QX", { id: "ana-id", nickname: "Ana", kind });

    expect(view).toEqual({
      ...initialRaceView,
      code: "K7M2QX",
      phase: RacePhase.WAITING,
      hostId: "ana-id",
      members: [{ playerId: "ana-id", nickname: "Ana", guest, title: undefined }],
    });
  });
});

const ana = { playerId: "ana-id", nickname: "Ana" };
const ben = { playerId: "ben-id", nickname: "Ben" };

const lobby: ServerBody = {
  case: "roomState",
  value: {
    code: "K7M2QX",
    phase: RacePhase.WAITING,
    hostPlayerId: "ana-id",
    members: [ana, ben],
    raceId: "race-0",
  },
};
const racing: ServerBody = {
  case: "roomState",
  value: { phase: RacePhase.RACING, members: [ana, ben], raceId: "race-1" },
};
const countdown: ServerBody = {
  case: "countdown",
  value: {
    raceId: "race-1",
    startAt: BigInt(5000),
    textId: "text-a",
    text: "go fast",
    participantIds: ["ben-id", "ana-id"],
  },
};
const benFinished: ServerBody = {
  case: "playerFinished",
  value: { raceId: "race-1", playerId: "ben-id", durationMs: 900, wpm: 93.3, accuracy: 1 },
};
const results: ServerBody = {
  case: "raceResults",
  value: {
    raceId: "race-1",
    placings: [
      { playerId: "ben-id", nickname: "Ben", position: 1, durationMs: 900, wpm: 93.3, accuracy: 1 },
      { playerId: "ana-id", nickname: "Ana", didNotFinish: true },
    ],
  },
};
const rejected: ServerBody = {
  case: "error",
  value: { code: ErrorCode.REJECTED_KEYSTROKES, message: "a key was typed later than it arrived" },
};

describe("reduceRace", () => {
  it("shows the room", () => {
    expect(after(initialRaceView, lobby)).toEqual({
      code: "K7M2QX",
      phase: RacePhase.WAITING,
      hostId: "ana-id",
      members: [
        { ...ana, guest: false, title: null },
        { ...ben, guest: false, title: null },
      ],
      startsAt: null,
      raceId: "race-0",
      race: null,
      results: null,
      outcome: null,
      error: null,
    });
  });

  it("knows who is a guest", () => {
    const { members } = after(initialRaceView, {
      case: "roomState",
      value: { members: [{ ...ana, guest: true }, ben] },
    });
    expect(members.map(({ guest }) => guest)).toEqual([true, false]);
  });

  it("knows the rank of each ranked member", () => {
    const ranks = [
      [RaceTitle.KEYSTARTER, "keystarter"],
      [RaceTitle.TYPIST, "typist"],
      [RaceTitle.WORDSMITH, "wordsmith"],
      [RaceTitle.TYPEMASTER, "typemaster"],
      [RaceTitle.GOD_OF_TYPING, "god_of_typing"],
    ] as const;
    for (const [sent, title] of ranks) {
      const { members } = after(initialRaceView, {
        case: "roomState",
        value: { members: [{ ...ana, title: sent, rating: 1050 }, ben] },
      });
      expect(members.map((member) => member.title)).toEqual([title, null]);
    }
  });

  it("knows when a quick race starts, until the wait is over", () => {
    const waiting = after(initialRaceView, {
      case: "roomState",
      value: { phase: RacePhase.WAITING, members: [ana], startsAt: BigInt(7000) },
    });
    expect(waiting.startsAt).toBe(7000);

    const started = after(waiting, {
      case: "roomState",
      value: { phase: RacePhase.COUNTDOWN, members: [ana] },
    });
    expect(started.startsAt).toBeNull();
  });

  it("starts a race with everyone at zero, in the server's order", () => {
    expect(after(initialRaceView, lobby, countdown).race).toEqual({
      id: "race-1",
      textId: "text-a",
      text: "go fast",
      startAt: 5000,
      racers: [
        { ...ben, ghostWpm: null, correctLength: 0, finish: null },
        { ...ana, ghostWpm: null, correctLength: 0, finish: null },
      ],
    });
  });

  it("puts ghosts in the race with their speed, but not in the room", () => {
    const view = after(initialRaceView, lobby, {
      case: "countdown",
      value: {
        raceId: "race-1",
        participantIds: ["ben-id", "ana-id", "ghost-id"],
        ghosts: [{ playerId: "ghost-id", nickname: "Ghost · 55 WPM", ghostWpm: 55 }],
      },
    });

    expect(view.race?.racers.map((r) => [r.nickname, r.ghostWpm])).toEqual([
      ["Ben", null],
      ["Ana", null],
      ["Ghost · 55 WPM", 55],
    ]);
    expect(view.members).toMatchObject([ana, ben]);
  });

  it("moves the racers without changing the previous view", () => {
    const before = after(initialRaceView, lobby, countdown, progress("race-1", ["ben-id", 2]));
    const now = after(before, progress("race-1", ["ana-id", 4], ["nobody", 6]));

    expect(now.race?.racers.map((r) => r.correctLength)).toEqual([2, 4]);
    expect(before.race?.racers.map((r) => r.correctLength)).toEqual([2, 0]);
  });

  it("fills a finisher's bar, even if their last progress never arrived", () => {
    const view = after(initialRaceView, lobby, countdown, benFinished);

    expect(view.race?.racers).toEqual([
      {
        ...ben,
        ghostWpm: null,
        correctLength: 7,
        finish: { durationMs: 900, wpm: 93.3, accuracy: 1 },
      },
      { ...ana, ghostWpm: null, correctLength: 0, finish: null },
    ]);
  });

  it("ignores progress and finishes from another race", () => {
    const view = after(initialRaceView, lobby, countdown);

    expect(
      after(view, progress("race-0", ["ana-id", 4]), {
        case: "playerFinished",
        value: { raceId: "race-0", playerId: "ana-id", durationMs: 800 },
      }),
    ).toEqual(view);
  });

  it("shows someone who joined mid-race the room and the results", () => {
    const view = after(initialRaceView, racing, benFinished, results, racing);

    expect(view.race).toBeNull();
    expect(view.results?.map((p) => p.nickname)).toEqual(["Ben", "Ana"]);
  });

  it("tells you what the race changed for you", () => {
    const goal = { title: RaceTitle.WORDSMITH, from: 900, rating: 1050 };
    const mine: ServerBody = {
      case: "raceResults",
      value: {
        raceId: "race-1",
        mine: {
          before: { races: 9 },
          after: { races: 10, rating: 1016, title: RaceTitle.TYPIST, next: goal },
          past: { bestWpm: 90, lastWpm: 80, weekAccuracy: 0.97 },
        },
      },
    };
    const view = after(initialRaceView, lobby, countdown, mine);
    expect(view.outcome).toEqual({
      change: {
        before: { races: 9, rating: null, title: null, next: null },
        after: {
          races: 10,
          rating: 1016,
          title: "typist",
          next: { title: "wordsmith", from: 900, rating: 1050 },
        },
      },
      past: { bestWpm: 90, lastWpm: 80, weekAccuracy: 0.97 },
    });

    expect(after(view, countdown).outcome).toBeNull();
    const unrated: ServerBody = { case: "raceResults", value: { raceId: "race-1", mine: {} } };
    expect(after(view, unrated).outcome).toEqual({ change: null, past: null });
    expect(after(view, results).outcome).toBeNull();
  });

  it("keeps the results and the error until the next race", () => {
    const finished = after(initialRaceView, lobby, countdown, rejected, results, racing);

    expect(finished.results?.map((p) => [p.nickname, p.position, p.didNotFinish])).toEqual([
      ["Ben", 1, false],
      ["Ana", 0, true],
    ]);
    expect(finished.error).toEqual({
      code: ErrorCode.REJECTED_KEYSTROKES,
      message: "a key was typed later than it arrived",
    });

    const rematch = after(finished, countdown);
    expect(rematch.results).toBeNull();
    expect(rematch.error).toBeNull();
  });

  it("clears the old race when another one ran meanwhile", () => {
    const before = after(initialRaceView, lobby, countdown, racing, rejected, results);
    const back = after(before, {
      case: "roomState",
      value: { phase: RacePhase.RACING, members: [ana, ben], raceId: "race-2" },
    });

    expect(back).toMatchObject({ raceId: "race-2", race: null, results: null, error: null });
  });

  const resumed: ServerBody = {
    case: "raceResumed",
    value: {
      race: {
        raceId: "race-1",
        startAt: BigInt(5000),
        textId: "text-a",
        text: "go fast",
        participantIds: ["ben-id", "ana-id", "ghost-id"],
        ghosts: [{ playerId: "ghost-id", nickname: "Ghost", ghostWpm: 55 }],
      },
      racers: [ben, ana, { playerId: "ghost-id", nickname: "Ghost", ghostWpm: 55 }],
    },
  };

  it("keeps the race on screen when you return to it", () => {
    const before = after(initialRaceView, lobby, countdown, progress("race-1", ["ben-id", 4]), rejected);

    expect(after(before, racing, resumed).race).toBe(before.race);
    expect(after(before, racing, resumed).error).toBe(before.error);
  });

  it("builds the race after a reload, with the names of people who left", () => {
    const view = after(
      initialRaceView,
      { case: "roomState", value: { phase: RacePhase.RACING, members: [ana], raceId: "race-1" } },
      resumed,
    );

    expect(view.race).toMatchObject({ id: "race-1", textId: "text-a", text: "go fast", startAt: 5000 });
    expect(view.race?.racers.map((r) => [r.nickname, r.ghostWpm])).toEqual([
      ["Ben", null],
      ["Ana", null],
      ["Ghost", 55],
    ]);
  });

  it.each<ServerBody>([
    { case: "welcome", value: { playerId: "ana-id" } },
    { case: "pong", value: { clientTime: 5 } },
    { case: undefined },
  ])("leaves the view alone for a message it doesn't show: $case", (body) => {
    const view = after(initialRaceView, lobby, countdown);

    expect(after(view, body)).toBe(view);
  });
});
