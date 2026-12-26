# 12. Layers in the Go server

**Status:** Accepted

## Context

The rules of the game were spread over the server. The database package also ran the cheat check and worked out the new race ratings, and the web handler for a finished test also scored it. To read or test one rule, you had to go through a database or a web request, and nothing stopped more rules from ending up there.

## Decision

- The packages in `backend/internal` have four layers, and each package only uses its own layer and the ones below it:

  | Layer | Packages | What they do |
  |---|---|---|
  | Entry points | `api`, `game`, `admin`, `frontdoor`, `retention`, `visitor` | Take a request, a race or a timer, and answer it |
  | Results | `results` | Decide what a finished test or race is worth |
  | Storage and outside services | `store`, `account`, `captcha`, `mail` | Talk to Postgres, Firebase, Cloudflare and the mail server |
  | Rules | `engine`, `content`, `cheat`, `rating`, `player` | Plain calculations, without libraries, network or files |

- **`results` decides what counts.** It scores a finished test from its keystrokes, refuses impossible ones, runs the cheat check and works out the new ratings. `api` turns its answers into HTTP. `game` still referees a race key by key while it runs, and hands the finished race to `results`.
- **`store` only reads and writes.** It's also the only one of these packages that uses the database.
- New ratings have to be worked out while the players' rows are locked, or two races that end together could lose a change. So `results` hands `store.SaveRace` a function, which `store` calls inside its transaction.
- A result saved without its checks counts as unchecked. It stays off the leaderboards until `task admin -- rescore` checks it.
- A Go test, `backend/internal/layers_test.go`, reads the imports and fails CI on a wrong one. A new package has to be added to its list.

## Consequences

- A change to a rule is made in one package, and tested without a web request.
- `store` still knows how many rated races and how many minutes of typing the leaderboards ask for, because Postgres does that filtering. It also skips recordings that wouldn't work as ghosts.
- Code that saves a race needs both `store` and `results`.
