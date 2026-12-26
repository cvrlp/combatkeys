# 9. Leaderboards and the cheat check

**Status:** Accepted

## Context

Accounts ([ADR 8](0008-accounts-through-firebase.md)) need something to compete for: a list for each time and words test. [ADR 6](0006-time-and-words-tests.md) said nothing public should rank those results before cheat checks exist, because the key times come from the browser. The Python worker that will look deeper at `anticheat_jobs` ([ADR 3](0003-anticheat-outbox.md)) is still some way off, so the lists need a simpler check that runs now.

A public list also needs someone to look after it. Until there's an admin page, the owner needs another way to remove a result or ban an account, and a ban should also end a race that's under way.

## Decision

**Consistency**

- Every result gets a number from 0 to 100 for how steady the typing was. The keys in each full second are counted, leaving out Backspace, and the number is `100 × (1 − standard deviation ÷ average)`, never below 0. The last part-second is left out, so it can't look like a slowdown. A test with fewer than 2 full seconds gets 100.
- Both engines work it out, with shared cases in `spec/conformance/consistency/`. The browser shows its own number when a test ends. The server works it out again and saves that one.
- The `rules_version` stays the same, because WPM and accuracy are scored exactly as before.

**The cheat check**

- It runs in the Go server on every save, solo tests and races alike, and the verdict is saved with the result. It looks for two things a person can't do:

  | Verdict | When |
  |---|---|
  | `too_fast` | 10 keys in a row with less than 150 ms between the first and the last (about 700 WPM), leaving out Backspace |
  | `too_even` | At least 40 gaps between keys, with a standard deviation under 0.2 of their average. Pauses over a second are left out |

- Backspace doesn't count for `too_fast`, because holding it down can repeat faster than that limit.
- A failed result is saved like any other and keeps its anti-cheat job. It's only kept off the lists.
- **The player isn't told.** No page or API answer mentions the verdict, because a message would teach cheaters where the limits are.

**The lists**

- There's one list for each length (15, 30 and 60 seconds; 10, 25 and 50 words), for all time and for today, which starts at midnight in Manila. Each account appears once, with its best result. The order is WPM, then accuracy, then whoever got there first, and no two accounts share a place.
- An account is placed once it has typed for 5 minutes in total, unless it's banned or has hidden itself. Guests are never placed. The minimum was 30 minutes until 2026-12-26, when every list on the day-old site was still empty.
- Each request works out its list with one SQL query. There's no cache and no table of places to keep in step, so a ban, a removed result or a hidden account shows at once. Two indexes keep it quick: with 2,000 accounts and 400,000 results, a list took 37 ms and a profile's places 80 ms.

**Bans and removed results**

- A ban is saved in one transaction: it marks the account, deletes its sessions and sends a Postgres `NOTIFY`. The game server listens on a connection of its own and closes the account's race connections with `ERROR_CODE_SIGNED_OUT`. This needs no new endpoint or secret, and a future admin page can use the same path.
- After that, the Firebase user is disabled and its sign-ins are revoked. Our own database also refuses the account, so the ban holds even if that step fails. The command then says to run it again.
- Removing a result sets a time instead of deleting the row, so it can be undone.
- `cmd/admin` is a small second program for all of this: banning, removing and restoring results, clearing a bio, listing recent results with their verdicts, and checking results saved before the check existed.

**Key times**

- The browser dates each key from when it was pressed, not when the page got to it. Otherwise, keys that waited behind a frozen page would arrive in a burst and look like cheating.
- In a race, a key is never dated more than a second back. The server refuses a last key that arrives more than 2 seconds late, beyond the connection's own delay, so a longer freeze would cost an honest racer the finish.

## Consequences

- The check catches simple scripts, not careful ones. A script that copies a person's uneven rhythm passes, and so does a replay of real typing. The server still can't tell whether 60 real seconds went by, and someone could still look for a seed with short words (ADR 6). The worker and the owner's eye remain the next line.
- An honest person could fail the check without knowing why they aren't placed. The limits were set with room to spare, and they should be checked against real typing before launch.
- A cheater can still guess. Their profile shows the failed result as their best with no place beside it, or with a lower place than it deserves.
- Every saved result counts towards the 5 minutes, including failed and removed ones.
- `rescore` only checks results that have no verdict yet. If a limit or the formula changes, the old verdicts must be cleared first. It also needs the keystrokes, so only clear the verdicts of results that still have them. A result with neither stays off the lists.
- A notice sent while the server is reconnecting to Postgres is lost. The ban still holds, because the sessions are already gone, but the banned player can finish a race that's under way.
- Other open pages of a banned account find out at their next request.
- A banned person can still play as a guest or make a new account, because the site doesn't track IP addresses. A new account needs only 5 minutes of typing before it's placed, so the minimum slows a cheater down very little. It can go up again as the site grows.
- The rules for who is placed appear in two queries, one for the lists and one for a profile's places, because sqlc can't share part of a query. They must change together.
- Every request does the full work. If the lists get slow, a short cache is the first thing to try, and the public endpoint needs a rate limit before launch.
- Still to come: race ratings and their list (Phase 3.7c), the admin page after launch, and running `cmd/admin` on the host (Phase 3.5).
