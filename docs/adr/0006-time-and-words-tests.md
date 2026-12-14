# 6. Time and words tests

**Status:** Accepted

## Context

Most first visitors come alone and expect a typing test with random words, either against a timer or for a set number of words. CombatKeys only had book passages, where every mistake must be fixed before you can go on.

In a timed test, people expect to keep going after a mistake. The words are also different every time, and the server has to know which ones a player saw without trusting the browser.

## Decision

- **Separate rules:** in time and words tests, you can leave mistakes behind, but a word with a mistake in it doesn't count toward your WPM. Passages and races keep their own rules.
- **Separate version numbers:** passages are scored by `rules_version` 1, and time and words tests by 2. The number alone says how a result was scored.
- **The server picks the words from a seed:** it sends the words and the seed, and the browser sends the seed back with the keystrokes. The server makes the same words again and works out the score itself. Nothing is stored until a test is finished.
- **The words are saved with the keystrokes,** so an old result can be scored again even after the word list changes.
- **Abandoned tests aren't saved:** a timer runs out even when nobody is typing. If the last key came more than 5 seconds before the end, the server refuses the result.
- **No ghosts from these tests,** because races use passages. The results do count toward the average speed that matches a player with ghosts.

## Consequences

- The TypeScript and Go engines each have two sets of rules, and each set has its own shared test cases.
- Results from different kinds of test can't be compared fairly, so leaderboards will need a separate list for each mode and length.
- The times come from the browser, so the server can't tell whether 60 real seconds went by. Solo passages have the same limit.
- Nobody can send their own words, but someone could try many seeds until one gives short words. Both gaps are work for the anti-cheat worker, and nothing public should rank these results before it exists.
- The same seed must keep giving the same words, and a test checks that. If the word list changes, tests that are open at that moment are scored against other words: a timed one is saved with almost 0 WPM, and a words test is usually refused. The first change to the list should therefore add a list version next to the seed.
- A cookie remembers the last kind of test, so the server can send the right one at once. Safari deletes such cookies after 7 days, and then the default of 60 seconds returns.
