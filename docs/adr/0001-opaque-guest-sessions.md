# 1. Opaque guest session tokens

**Status:** Accepted

## Context

Every visitor plays as a guest from their first visit, without signing up. Their results, their ghost consent and, later, a linked account all hang off one `players` row, so the browser needs a credential that identifies that player on every request.

There were two common options:

- a signed token, such as a JWT, that the server can check without reading the database;
- a random, meaningless ("opaque") token that the server looks up in the database.

## Decision

- `POST /v1/session` creates a guest player and a session. If the request already has a valid session cookie, it returns that player instead.
- The token is 32 random bytes from `crypto/rand`, base64url-encoded, and sent in the `ck_session` cookie. The cookie is `HttpOnly`, `Secure` and `SameSite=Lax`, lasts a year, and its domain comes from `COOKIE_DOMAIN`. That lets the web app on the root domain and the API on `api.<domain>` share it.
- Postgres stores only the token's SHA-256 hash (`sessions.token_hash`), with an expiry time. Each request hashes the cookie and looks the hash up by primary key.

## Consequences

- A session can be revoked by deleting its row. Deleting a player deletes their sessions too.
- A copy of the database doesn't contain usable tokens, only their hashes. A fast hash like SHA-256 is enough here, because a 256-bit random token can't be guessed the way a password can.
- Every request with a session costs one primary-key lookup. That's fine at demo traffic. If measurements ever show it matters, a cache can absorb it.
- The token carries no data, so the browser asks `GET /v1/me` for the player. The cookie is `HttpOnly`, so scripts couldn't read it anyway.
- Signing in later can link an account to the existing guest player, so its history carries over.
