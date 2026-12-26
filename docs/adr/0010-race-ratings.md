# 10. Race ratings

**Status:** Accepted

## Context

The leaderboards ([ADR 9](0009-leaderboards-and-the-cheat-check.md)) rank typing tests, but nothing yet says who wins races. An average speed or a count of wins wouldn't be fair: the first ignores who won, and the second rewards whoever plays most or meets the weakest opponents. A rating should go up more for beating someone strong than for beating someone weak.

Most races on a new site are against ghosts ([ADR 5](0005-ghosts.md)) or guests, and private rooms let friends decide who wins. So the rating also needs rules for which races count.

## Decision

**What counts**

- Only quick races count, and only between the accounts in them. Ghosts and guests are skipped, so a race with two accounts and two ghosts compares one pair. A race with fewer than two accounts to compare changes nothing.
- A racer is also left out if they're banned or their account is gone when the race is saved, or if their result fails the cheat check. The others are still compared with each other. Otherwise a script could take points from honest people.
- Not finishing loses to everyone who finished, and two who didn't finish tie. So leaving a race is never better than finishing last.
- A win is first place in the whole race. If a ghost or a guest is first, nobody gets a win.

**The formula**

- It's Elo, as in chess. Everyone starts at 1000. For each pair, the expected score is `1 / (1 + 10^((theirs − mine) / 400))`, and the real score is 1 for the higher place, 0.5 for a tie and 0 for the lower place.
- Elo is made for two players, so a race is treated as a match against each of the others. The change is `32 / (n − 1)` times the sum of (real − expected) over the other `n − 1` accounts. Without that division, a race of four would move ratings three times as much as a race of two. This way a race moves nobody by more than 32 points, whatever its size.
- Points only move between racers. What one gains, the others lose.
- The formula is a package of its own, `internal/rating`, with no database or clock.

**Rank names**

| Rating | Name |
|---|---|
| under 900 | Keystarter |
| 900–1049 | Typist |
| 1050–1249 | Wordsmith |
| 1250–1499 | Typemaster |
| 1500 and up | God of Typing |

- The cutoffs come from a simulation of made-up accounts, with races of two to four:

  | Rated races each | In the top rank | In the lowest rank |
  |---|---|---|
  | 30 | nobody | 25–32% |
  | 100 | up to 5% | 33–40% |
  | 300 | 3–17% | 35–43% |

  The ranges come from how much a person's speed was made to vary from race to race. The number of accounts, from 30 to 1,000, made little difference.
- The server decides the rank name from the rounded rating, so a page can't show 1050 next to the name for 1049. The browser has the wording and the logos.
- The "all ranks" box lists every rank with its ratings, so the browser also has a copy of the cutoffs, the starting rating and the 10 races. It only shows them. Both sides are tested against `spec/conformance/ranks/cutoffs.json`, so a copy that's out of date fails a test.
- The rating and the rank name stay hidden for the first 10 rated races, because early ratings jump around. The API leaves them out too.
- In code and in the API, `rank` already means a place on a list, so a rank name is called a `title`.

**Saving**

- Ratings change in the transaction that saves the race. Both are saved or neither is, and the race's primary key stops it from counting twice.
- That transaction first locks the accounts' rows, always in the order of their IDs. Two races that end together then can't overwrite each other's points or wait for each other forever, and a ban can't slip in halfway.
- The rating, the rated races and the wins are kept on `players`. Working them out from every past race on each request would get slower with every race.
- Each racer's rating before and after is kept on `race_participants`. It shows how a rating came about, and makes it possible to undo a cheater's effect later. Both are empty when the race didn't count for that racer.

**The list**

- It has accounts with 10 rated races that aren't banned or hidden, ordered by rating, then wins, for all time only. As in ADR 9, each request works it out, with no cache.
- The average WPM covers the account's quick races that passed the cheat check and weren't removed, including those against ghosts.

## Consequences

- Two people can still trade wins by entering quick races together at a quiet time. Always beating the same account slows down: 100 wins in a row lead to about 1310. Beating a fresh account every time leads to about 1490, and fresh accounts are free. Matching by skill (Phase 4) and the saved history will help to prevent or find this.
- Banning a cheater, or removing their result, doesn't give back the points they took. The history makes that possible, but nothing does it yet.
- Someone whose honest result fails the cheat check gets no points and isn't told why, as in ADR 9.
- The list fills slowly, because most quick races at launch are against ghosts or guests.
- Ratings spread out the longer people play, so the top rank gets less rare. The cutoffs rest on made-up players and should be checked against real ones. They're one table on the server, and changing it renames everyone at once without touching a rating. The shared file and the browser's copy change with it.
- There's no lowest rating. Someone who loses for many hundreds of races could drop below 0.
- If saving a race fails, the racers still see their results, but the race is lost and no rating changes. It's written to the log and not tried again.
- Deleting an account deletes its side of the history. The others keep their points and their own history.
- Ratings begin with the first race after this ships. Older races aren't rated.
- `cmd/testraces` saves made-up races for the browser tests and for trying things by hand. It refuses to run unless the Firebase project starts with `demo-`, and it must stay out of the live image.
- Still to come: showing the change right after a race, matching by rating (Phase 4), and a rate limit on the public list before launch (Phase 3.5).
