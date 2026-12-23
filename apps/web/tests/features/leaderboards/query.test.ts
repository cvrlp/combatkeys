import { describe, expect, it } from "vitest";
import { leaderboardHref, nextPage, parseQuery, previousPage, type LeaderboardQuery } from "@/features/leaderboards/query";

const DEFAULTS: LeaderboardQuery = {
  list: "test",
  mode: "time",
  length: 60,
  period: "all",
  page: 1,
};
const RACES: LeaderboardQuery = { list: "races", page: 1 };

describe("parseQuery", () => {
  it("shows time 60 of all time when nothing is asked for", () => {
    expect(parseQuery({})).toEqual(DEFAULTS);
  });

  it("reads every part of the list", () => {
    expect(parseQuery({ mode: "words", length: "25", period: "today", page: "3" })).toEqual({
      list: "test",
      mode: "words",
      length: 25,
      period: "today",
      page: 3,
    });
  });

  it("reads the race list, which has no length or period", () => {
    expect(parseQuery({ mode: "races" })).toEqual(RACES);
    expect(parseQuery({ mode: "races", length: "15", period: "today", page: "2" })).toEqual({
      list: "races",
      page: 2,
    });
  });

  it.each([
    ["a length that isn't a test", { mode: "time", length: "45" }],
    ["a length of the other kind of test", { mode: "words", length: "60" }],
    ["a length written another way", { mode: "time", length: "15.0" }],
    ["the book passages", { mode: "passage" }],
    ["a mode without a length", { mode: "words" }],
    ["a repeated part", { mode: ["words", "time"], length: "25" }],
    ["an unknown period", { period: "week" }],
    ["a repeated race list", { mode: ["races", "races"] }],
  ])("falls back for %s", (_, params) => {
    expect(parseQuery(params)).toEqual(DEFAULTS);
  });

  it.each(["0", "-1", "abc", "1.5", "1e1", "", "101"])("falls back to page 1 for %j", (page) => {
    expect(parseQuery({ page }).page).toBe(1);
  });

  it("goes up to page 100", () => {
    expect(parseQuery({ page: "100" }).page).toBe(100);
  });
});

describe("leaderboardHref", () => {
  it("leaves out page 1", () => {
    expect(leaderboardHref(DEFAULTS)).toBe("/leaderboards?mode=time&length=60&period=all");
    expect(leaderboardHref(RACES)).toBe("/leaderboards?mode=races");
  });

  it.each<LeaderboardQuery>([
    { list: "test", mode: "words", length: 10, period: "today", page: 7 },
    { list: "races", page: 7 },
  ])("opens the same $list list again", (query) => {
    const { searchParams } = new URL(leaderboardHref(query), "http://localhost");
    expect(parseQuery(Object.fromEntries(searchParams))).toEqual(query);
  });
});

describe("the pages on either side", () => {
  it("are the ones before and after", () => {
    const query = { ...DEFAULTS, page: 3 };
    expect(previousPage(query)).toEqual({ ...DEFAULTS, page: 2 });
    expect(nextPage(query, true)).toEqual({ ...DEFAULTS, page: 4 });
    expect(nextPage(RACES, true)).toEqual({ list: "races", page: 2 });
  });

  it("stop at the first page", () => {
    expect(previousPage(DEFAULTS)).toBeNull();
  });

  it("stop when there are no more accounts", () => {
    expect(nextPage(DEFAULTS, false)).toBeNull();
  });

  it("stop at page 100, the last one the server has", () => {
    expect(nextPage({ ...DEFAULTS, page: 100 }, true)).toBeNull();
  });
});
