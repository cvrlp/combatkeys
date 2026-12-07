# Conformance cases

Shared test cases for the TypeScript engine (`packages/engine`) and the Go engine (`backend/internal/engine`). Both must pass every file here.

Each file: replay `events` with `applyKey` starting from `createState(text)`, then compare the final state and `computeStats` with `expected`.

```json
{
  "name": "string",
  "rulesVersion": 1,
  "text": "string",
  "events": [{ "key": "h", "t": 0 }],
  "expected": {
    "correctLength": 0, "wrong": "", "finished": false,
    "totalKeystrokes": 0, "correctKeystrokes": 0, "durationMs": 0,
    "wpm": 0, "rawWpm": 0, "accuracy": 0, "progress": 0
  }
}
```

- `key` is one character or `"Backspace"`. `t` is integer milliseconds since the test started.
- Integers, strings and booleans must match exactly. `wpm`, `rawWpm`, `accuracy` and `progress` match within `0.01`.
- Changing any rule means bumping `rulesVersion` in both engines and in every case.
