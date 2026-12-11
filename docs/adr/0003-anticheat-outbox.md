# 3. A transactional outbox for anti-cheat jobs

**Status:** Accepted

## Context

The server is the referee: it scores every result by replaying the raw keystrokes. Deeper checks, such as looking for keystroke timing that's too regular to be human, will come later from a separate Python worker.

Every result saved before that worker exists still has to be checkable when it arrives. Publishing a job to a queue after saving the result can lose the job if the process stops between the two steps, and it would add a message broker that the demo doesn't otherwise need.

## Decision

- One Postgres transaction saves three things together: the result, its keystrokes (gzip-compressed JSON) and a row in `anticheat_jobs` with the status `pending`. Either all three are saved or none are. This pattern is called a transactional outbox.
- Results are unique per player and `Idempotency-Key`, and `anticheat_jobs.result_id` is unique. A retried submission therefore creates neither a second result nor a second job.
- The worker will take pending jobs from the table and mark each one `processed`, with the time it finished.

## Consequences

- No job can be lost, and no broker is needed. Jobs simply wait in the table until the worker exists.
- A test makes the `anticheat_jobs` insert fail and checks that the result and its keystrokes are rolled back.
- Postgres acts as the queue. That's enough at this volume. A broker such as NATS is only worth adding if measurements call for it.
- Pending jobs keep their keystrokes alive. A planned retention cleanup will put a limit on how long they're kept.
