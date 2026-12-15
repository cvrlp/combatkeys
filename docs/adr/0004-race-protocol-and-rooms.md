# 4. The race protocol and rooms

**Status:** Accepted. [ADR 7](0007-rejoining-and-shutdown.md) changes three of its consequences: losing the connection, restarting the server, and a panic in one room.

## Context

In a race, players see each other move as they type, and the placings have to be fair. The server is the referee, so it can't trust a WPM, a finish time or a clock that comes from a browser.

The demo runs on one server, but moving to several shouldn't mean a rewrite.

## Decision

- **Messages:** Protobuf in binary WebSocket frames, defined in `proto/` and generated for Go and TypeScript by buf. Every message carries a protocol version, and the server refuses a browser that uses a different one.
- **Rooms:** each room is one goroutine that owns all of its state. Other code sends it commands over a channel.
- **Finding a room:** only `Service` looks rooms up, through the `RoomDirectory` interface. Today that's a map in memory.
- **Keystrokes:** browsers send raw keystrokes about every 100 ms, never results. The room runs each one through the same engine as solo tests, and works out progress, finish times and placings itself.
- **Clocks:** the browser estimates its offset from the server's clock with five pings, so everyone starts at the same moment. The server doesn't trust that estimate. It rejects keys timed later than they arrived, and finishes that arrive too long after they were typed. Both checks have a small tolerance, and the second also allows for the round trip the server measured.

## Consequences

- Room state needs no locks, and tests run races on a fake clock, so they finish instantly.
- A slow database call holds up only its own room. A player whose connection can't keep up is disconnected instead of slowing the others down.
- Rooms live in memory, so production has to run exactly one server, and restarting it ends every race.
- Running more servers needs a shared directory that says which server holds each room. `Lookup` returns a `*Room` from the same process today, so its signature will change, but only `Service` calls it.
- Losing the connection mid-race counts as "did not finish" until reconnecting is added.
- A panic in one room stops the whole server until rooms recover from their own.
- Adding a field doesn't break browser tabs that are already open. Changing or removing one does, and needs a new protocol version. `buf breaking` can catch that, but CI doesn't run it yet.
- Binary messages are harder to read in the browser's developer tools than JSON.
