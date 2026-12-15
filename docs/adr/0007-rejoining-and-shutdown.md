# 7. Rejoining and shutdown

**Status:** Accepted

## Context

A race lasts about a minute, and a lot can happen in that time. A phone switches from Wi-Fi to mobile data, someone reloads the page, the site is updated, or one room hits a bug. Until now each of these ruined the race: a lost connection counted as "did not finish", an update ended every race without a word, and a panic in one room stopped the whole server ([ADR 4](0004-race-protocol-and-rooms.md)).

Coming back must not become a way to cheat. The server stays the referee and checks every key and every finish exactly as before.

## Decision

- **The server holds your place for 15 seconds.** When a racer's connection drops during the countdown or the race, the room keeps their seat and every key it accepted from them. Joining again with the same session brings the race back: the text, the start time, their own keys and the names of everyone who started. In the lobby and after the results nothing is held, because coming back is just joining again. 15 seconds is enough for a reload or a network switch, and the others wait at most that long for someone who really left.
- **The server keeps the keys, not the browser.** After a reload the browser has nothing. When it reconnects, it compares its own keys with the server's and sends only the missing ones. A quick race's address is always `/race`, so the page remembers its room in `sessionStorage`, which survives a reload but belongs to one tab.
- **Keys belong to a race.** Every batch carries the race ID, and a room drops keys sent for any other race. Without this, a late or resent key from the last race would land in the rematch, and the server would disqualify the racer for an impossible time. The messages changed, so the protocol version went to 2.
- **A finish typed while offline counts from the moment you're back.** The server refuses a finish that arrives more than 2 seconds, plus the round trip, after it was typed, because otherwise anyone could claim a faster time. So the browser sends the finishing key with the time of the reconnect. The racer loses those seconds but not the race, and the check stays as strict as it was.
- **Leaving is different from losing the connection.** Leaving the race inside the site sends a `Leave` message and gives up the seat at once, as before. Only a connection that ends without one holds the seat. Someone who left on purpose and comes back is a newcomer: they wait for the next race, or a quick race that has started refuses them.
- **A second tab takes over the race** with everything typed so far. The server closes the first tab's connection, so two tabs never type for one seat.
- **The browser reconnects by itself.** It notices a lost connection from the `close` event or from a ping that still has no answer when the next one is due, 5 seconds later. Asking "was my last ping answered?" instead of "how long was it quiet?" keeps a slowed-down background tab from looking lost. It retries at once and then every second, and gives up after 30 seconds. It never retries after an answer that can't change: the room is gone or full, another tab took over, the server is restarting, or the page is too old. It measures its clock offset once per page, because a second measurement could put a key before the previous one.
- **A crash stays in its room.** A room recovers from its own panic, logs the stack with the room code, and closes, telling its members the room is gone. Every other room keeps going.
- **The server lets races finish before it stops.** On a stop signal it refuses new rooms with `server_restarting` (503), `/readyz` answers 503, and rooms without a race under way close at once. Rooms with a race finish it, save it, send the results and then close. Racers can still rejoin meanwhile. After 3 minutes the remaining connections are closed with status 1012 (service restart). Fly.io allows at most 5 minutes. A second signal stops the program at once. The browser treats a restart as final and keeps the standings on screen.

## Consequences

- The other racers aren't told that someone dropped. Their mark stands still until they're back or out.
- Closing the tab looks the same as a reload, so the results can wait up to 15 seconds for someone who has really gone. If everyone drops during the race, it ends after 15 seconds, and only those who had already finished are placed. If everyone is gone when the countdown ends, the race is cancelled and nothing is saved.
- A racer who finishes while offline gets a slower time than they typed.
- The 30-second limit for not typing keeps running while someone is away. A racer who had already paused before the connection dropped can be out before the 15 seconds are up.
- Pages from before protocol version 2 can't race, and they don't say why. The site wasn't online yet, so no visitor has one. From now on an old page says the site was updated and asks for a reload.
- A crash still ends the race in its room, without results.
- Rooms still live in memory, so every update closes every private room, and its link stops working. Rooms that survive a restart need the shared room directory from Phase 4.
- An update can take up to 3 minutes. Fly.io's `kill_timeout` has to be longer than that, and its default is 5 seconds. Fly.io calls the limit best-effort, so a stop can still come sooner.
- While the only machine drains, `/readyz` tells Fly.io to send it no visitors, so the whole API is unreachable for that time. A blue-green deploy starts the new machine first, but a racer who drops during the update then reaches a machine that doesn't know their room. Phase 3.5 has to choose between the two.
- During a drain, starting a private room or a quick race fails with the usual error message. With a second machine those requests would go to the new one.
