# 8. Accounts through Firebase

**Status:** Accepted. The parts about emails were replaced by [ADR 13](0013-account-emails.md).

## Context

Until now everyone played as a guest ([ADR 1](0001-opaque-guest-sessions.md)): one `players` row per browser, found through an opaque session cookie. The site shouldn't launch without accounts, profiles and leaderboards. People must be able to sign up with Google, GitHub, or an email and a password, sign in on any device, and keep what they typed as a guest. Guests keep playing exactly as before.

The site has no budget, so sign-in must cost nothing. Three ways were compared:

| | Trade-off |
|---|---|
| **Firebase Authentication** | The least work, and no passwords in our code. But every account lives in two places, the emails come from a Firebase address, and sign-in depends on Google |
| Our own, in Go (passwords hashed with argon2id, Google's and GitHub's own sign-in, emails through Resend) | One account system, emails from our domain, and the most learning. But the most work, and we'd carry the responsibility for passwords |
| Clerk | Ready-made screens. But the free plan signs everyone out every 7 days, shows Clerk's branding, and its screens wouldn't match the site |

Ory (its free plan can't be used on a live site) and Keycloak (needs a paid server) were ruled out early. Firebase was chosen over our own for less work and no password responsibility. Its free Spark plan needs no card.

## Decision

- **Firebase only proves who someone is.** The browser signs in with Firebase's JS SDK, with pop-ups for Google and GitHub. It sends the Firebase ID token in an `Authorization: Bearer` header, and only where proof is needed: creating the account, signing in, and the actions that need a recent sign-in. The Go server checks the token with the Admin SDK's `VerifyIDTokenAndCheckRevoked`, which also refuses revoked tokens and disabled users, at the cost of one call to Google per check.
- **Our cookie stays the truth.** After that check, the server gives out the usual session cookie (ADR 1). The rest of the API and the race sockets keep using it and know nothing about Firebase. The browser loads Firebase only on the sign-in, account and settings pages. If Firebase still remembers someone our cookie doesn't, after "sign out everywhere" say, the sign-in page signs Firebase out quietly.
- **A new cookie on every sign-up and sign-in.** Signing up deletes the guest's sessions and starts a new one in the same transaction. Signing in ends the session the browser had before. So anyone who had copied or planted the old guest cookie isn't signed in as the account.
- **The guest becomes the account.** Signing up turns the current `players` row into the account: `kind` becomes `user`, and the row gains the Firebase user ID and the time of the sign-up. The username lives in `nickname`, unique among accounts ignoring capitals. Everything the guest typed, their ghost answer and their races stay theirs. Our database stores no email: Firebase has it, and we never need it.
- **Signing in to an existing account offers only the last guest result.** If this browser's guest finished a typing test in the last hour, the answer offers it, and the person saves it to the account or discards it. The offer is remembered on the new session, so only the browser that signed in can take it. Anything older is likely someone else's on a shared computer. The rest stays with the guest. Race results never move, because the race's own record would still point at the guest.
- **The two places are kept in step:**
  - The Firebase user is made first, then ours. The username is checked while it's typed, so a taken name rarely gets that far. If our API refuses the account, the browser deletes the new Firebase user.
  - A Firebase user with no account, because the username step was closed or the browser crashed, is a sign-up that never finished. Signing in answers `no_account`, and the browser shows the username step again. Cancelling it deletes the Firebase user.
  - If that Firebase user already has an account, signing up answers `account_exists`, and the browser signs in instead.
  - Deleting an account removes our rows first, then the Firebase user through the Admin SDK.
  - "Sign out everywhere" ends all of the account's sessions and revokes Firebase's. It and deleting the account both close the player's race connections with `ERROR_CODE_SIGNED_OUT`, which the browser doesn't retry. A race that loses a deleted racer is still saved for the others.
- **A recent sign-in for the dangerous actions.** Deleting the account and signing out everywhere need a token for the same account whose `auth_time` is at most 5 minutes old. Firebase asks for its own recent sign-in before sensitive changes such as the email or the password. The browser then asks the person to sign in again and retries once.
- **Usernames** are 3 to 16 characters and pass a word filter of our own. The first change is free, then one every 30 days. A new guest never draws an account's name.
- **Bots:** Cloudflare Turnstile, which is free, guards sign-up, and our server checks its token. Firebase slows down password guessing on its own.
- **Tests never touch the real Firebase.** Tests and local development use Firebase's Auth Emulator with the project `demo-combatkeys`, and Turnstile's test keys. The API's tests use fakes. The `account` package's tests run against an emulator on port 9199, and Playwright starts one on 9099. The emulator accepts unsigned tokens, so the server refuses to start with it unless the project's name starts with `demo-`, and refuses a service account key next to it.

## Consequences

- Every account exists in two places. A failure between the two steps can leave a Firebase user with no account, which shows up as an unfinished sign-up the next time that person signs in. If removing the Firebase user fails after our rows are gone, the error is logged, and that sign-in later leads to the username step as a new account.
- Sign-in depends on Google. While Firebase is down nobody can sign up or sign in, but anyone already signed in keeps playing on our cookie, and guests notice nothing.
- Each sign-in and each dangerous action costs a call to Google. Other requests and races cost nothing extra, and the typing test and races never load Firebase's code.
- The verification and reset emails come from a Firebase address and link to Firebase's own pages. Verification is asked for but not required.
- The reset request goes from the browser straight to Firebase, so Turnstile can't guard it. Someone could use up the free plan's 150 reset emails a day.
- The free plan's limits have to be checked before launch: sign-in for 50,000 users a month, 1,000 verification emails a day, and a "3,000 daily active users" line that Firebase's page doesn't explain.
- The emulator needs Java 21, on every developer's PC and in CI.
- Still to come:
  - **3.7b:** bans, "hide me from leaderboards", the consistency number, our cheat check and the test leaderboards. A banned person can still play as a guest or make a new account, because the site doesn't track IP addresses.
  - **3.7c:** race ratings.
  - **Phase 3.5:** rate limits on the new endpoints, emails from our own domain with our own page for their links, and a privacy page that names Firebase (Google) as where emails and passwords live.
