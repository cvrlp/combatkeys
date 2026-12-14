# 5. Ghost racers

**Status:** Accepted

## Context

A race needs opponents, but a new site often has one visitor at a time. That visitor should still get a race within seconds.

Made-up bots could fill the empty places, but they would only imitate how people type. The server already keeps the raw keystrokes of every result, so it can replay real runs instead. The way someone types can identify them, though, so showing their run to strangers needs their permission.

## Decision

- **A ghost is a replay of a real run on the same text.** The server plays the recorded keystrokes at their recorded times, through the same engine and the same placings as everyone else. Solo runs start 600 ms late, because their clock starts at the first key and leaves out the reaction time.
- **Only with permission:** runs come from solo tests and quick races, by players who said yes when asked. Runs from private races are never used. These rules live in one place, the `ghost_pool` view, and every query that picks a ghost reads from it.
- **A fair match:** the server picks runs close to the average speed of the people in the race, and never a racer's own.
- **Honest and anonymous:** ghosts are always labelled as ghosts. Browsers never receive the name or ID of the person who typed the run.
- **Marked results:** a result from a race with ghosts is saved with `vs_ghosts`, so ratings and leaderboards can leave it out.

## Consequences

- Someone who's alone waits 5 seconds for other people, and then the countdown starts.
- Ghosts need recordings. With too few, a race starts with fewer ghosts or none, so people have to type runs on the live site before launch.
- If a player changes their answer to no, their runs stop being picked at once, without a cleanup job. The API supports this, but the site has no page for it yet.
- Races that are already saved keep the ghost's place, without a name. Deleting a player deletes their runs too.
- A run is only replayed under the rules that scored it. Changing the typing rules empties the pool until people type again.
- The planned keystroke cleanup has to spare the runs in the pool.
- Until the anti-cheat worker exists, only basic checks such as a speed limit stop a cheated run from becoming a ghost.
