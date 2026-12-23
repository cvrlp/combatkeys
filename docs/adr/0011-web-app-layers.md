# 11. Layers in the web app

**Status:** Accepted

## Context

The web app started with one flat folder per topic. As it grew, those folders began to depend on each other in circles: `components` used code from `account`, `race` and `typing`, which all used `components` back. The names and bars of the race ranks lived in `account`, although races and leaderboards show them too. Two folders held more than 40 files each. Nothing in CI noticed any of this.

## Decision

- The code in `apps/web/src` has four layers, and each one only uses the layers below it:

  | Layer | What's in it |
  |---|---|
  | `app/` | The pages: they load data and pick what to show |
  | `site/` | The header, the footer and the navbar |
  | `features/` | `account`, `leaderboards`, `race` and `typing-test` |
  | `shared/` | What more than one feature needs |

- **Features don't use each other.** What two of them need moves to `shared/`.
- `shared/` has two levels. `player`, `ranks` and `typing` know about the game and don't use each other. They can use the rest, which doesn't use them: `api`, `components`, `lib` and `monitoring`.
- Files in the same folder import each other with `./`. Everything else uses `@/`.
- `src/` holds no tests. The unit tests are in `apps/web/tests`, in the same folders as the code they test, and the typing engine's are in `packages/engine/tests`. The browser tests in `apps/web/e2e` have a folder for each feature, one for the site around them, and `support/` for what they share.
- ESLint checks the layers (`import/no-restricted-paths`), so a wrong import fails CI. The rule reads the folder names from disk, which covers new folders too. A unit test in `src/` fails CI as well.

## Consequences

- To change a feature, one folder is enough to look at, and a feature can be removed without breaking another.
- Sharing something takes one more step: moving it to `shared/`.
- Moving or renaming a file means moving its test too.
- Circles between files in the same folder aren't checked. The ESLint rule for that made linting about 30 seconds slower.
