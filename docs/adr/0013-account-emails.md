# 13. Our own account emails

**Status:** Accepted. Replaces the parts of [ADR 8](0008-accounts-through-firebase.md) about emails.

## Context

Three things send an email: signing up, a forgotten password, and changing the address. The browser used to ask Firebase to send them. Those emails are plain, come from a Firebase address and open a Firebase page. Firebase also locks the text of the sign-up and email-change emails for every project, and it blocked all template changes for ours. The reset request went straight from the browser to Firebase, so Turnstile couldn't guard it.

The site has no budget and no domain of its own. That rules out services like Resend, which need a domain to send from.

## Decision

- **Our Go server writes and sends the emails.** The Admin SDK makes Firebase's one-time code. We put it in a link to our own page and send the email over SMTP from the support Gmail account, with an app password.
- **Our page finishes the job.** `/account/email` gives the code back to Firebase from the browser, and for a reset it asks for the new password there. Firebase still owns the codes, so no secret of ours is in the email. The page reads the same `mode` and `oobCode` that Firebase's links use, so it would also work as Firebase's action URL if that is ever unblocked.
- **Who can ask:**
  - A reset needs a passed bot check. The answer is the same whether or not an account uses the address.
  - Confirming an address needs the account's session and its Firebase token, and goes only to the address in that token.
  - Changing the address also needs a sign-in from the last 5 minutes.
- **Limits:** three emails at once and then one every 10 minutes, for each address and for each account that changes its address. All emails together stop at about 460 a day, because Gmail allows 500. The counts are kept in memory, like the other limits.
- **Firebase is the fallback.** If our server can't send, because Gmail is down, the daily limit is near or no password is set, it answers 5xx and the browser lets Firebase send its plain email. A refusal, like a failed bot check, never falls back.
- **Nothing private in the logs.** Mail errors keep only the server's number, because its text can repeat the address.
- **Locally** the emails go to a small pretend mailbox, `apps/web/e2e/support/mailbox.ts`. The browser tests read it and open the links.

## Consequences

- Emails look like the site, and people stay on our address from sign-up to the last click.
- The Gmail account's Sent folder keeps a copy of each email, with its address and its link. Links work once. The privacy page says so.
- Changing that Google account's password ends its app passwords. Emails then fall back to Firebase's until a new one is set, and the server reports an error each time.
- Someone can still skip our bot check by asking Firebase directly, because the browser's API key is public. That uses up Firebase's daily limit, not ours.
- A reset takes a little longer when the address has an account, which could give that away. Signing up already says when an email is taken, so this adds nothing new.
- The limits in memory start over when the server restarts. With more than one server they have to move to Redis.
- Moving to an email service later means changing only the SMTP settings.
