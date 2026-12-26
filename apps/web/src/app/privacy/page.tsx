import type { Metadata } from "next";
import { useId, type ReactNode } from "react";
import { Page } from "@/shared/components/Page";

export const instant = false;

export const metadata: Metadata = {
  title: "Privacy · CombatKeys",
};

const CONTACT_EMAIL = "combatkeys.support@gmail.com";
const LAST_CHANGED = "26 December 2026";

function Section({ title, children }: { title: string; children: ReactNode }) {
  const id = useId();
  return (
    <section
      aria-labelledby={id}
      className="grid gap-x-16 gap-y-4 border-b border-line/60 py-10 last:border-b-0 md:grid-cols-[minmax(0,1fr)_minmax(0,3fr)]"
    >
      <h2 id={id} className="text-fg">
        {title}
      </h2>
      <ul className="flex max-w-170 min-w-0 flex-col gap-3 text-sm leading-relaxed text-muted">{children}</ul>
    </section>
  );
}

function Item({ label, children }: { label: string; children: ReactNode }) {
  return (
    <li>
      <span className="text-fg">{label}</span> {children}
    </li>
  );
}

function Contact() {
  return (
    <a href={`mailto:${CONTACT_EMAIL}`} className="wrap-anywhere text-accent hover:text-accent-bright">
      {CONTACT_EMAIL}
    </a>
  );
}

export default function PrivacyPage() {
  return (
    <Page>
      <div className="flex w-full flex-1 flex-col py-10">
        <div className="border-b border-line/60 pb-6">
          <h1 className="text-4xl text-accent">privacy</h1>
          <p className="mt-2 max-w-170 text-sm leading-normal text-muted">
            What CombatKeys keeps about you, why, and for how long. There are no ads and no
            analytics, and we don&apos;t sell your data. Last changed {LAST_CHANGED}.
          </p>
        </div>

        <Section title="what we keep">
          <Item label="Your keystrokes.">
            The keys you press in typing tests and races, and when you pressed them.
          </Item>
          <Item label="Your results.">
            Speed, accuracy, time, who you raced and how it ended, and whether the typing looked
            automated.
          </Item>
          <Item label="Your name.">
            A random one if you play as a guest, or the username you choose.
          </Item>
          <Item label="Your ghost answer.">
            Whether your runs may appear as ghosts in other people&apos;s races.
          </Item>
          <Item label="For accounts:">
            your race rating, and the bio and links you add to your profile.
          </Item>
          <Item label="Email and password.">
            These go to Firebase, Google&apos;s sign-in service, and not into our own database. We can
            see your email address there, but never your password.
          </Item>
          <Item label="Emails we send you.">
            To confirm or change your address, or to reset your password. Gmail sends them, and our
            mailbox keeps a copy.
          </Item>
          <Item label="Technical logs.">
            Which page or action was requested, when, and what went wrong. A profile&apos;s address
            includes its username, but your email address, your network address and what you typed
            are never in them.
          </Item>
          <Item label="Your network (IP) address.">
            Our server uses it for a few minutes to stop floods of requests, and doesn&apos;t save it.
          </Item>
        </Section>

        <Section title="why we keep it">
          <Item label="To run the game.">
            Our server works out every result from the keystrokes, which also lets it spot cheating.
          </Item>
          <Item label="To show your progress.">
            Your history, profile, leaderboard places and race rating come from your results.
          </Item>
          <Item label="For ghosts, only if you said yes.">
            Your runs can then be replayed as opponents. A ghost never shows your name.
          </Item>
        </Section>

        <Section title="who can see it">
          <Item label="People in the same race">see your name, your progress and your result.</Item>
          <Item label="Everyone">
            can see an account&apos;s profile: username, bio, links, results and race rating. Accounts can
            also appear on the leaderboards. You can turn that off in the settings, but your profile
            stays public.
          </Item>
          <Item label="Guests">have no profile and never appear on the leaderboards.</Item>
        </Section>

        <Section title="how long we keep it">
          <Item label="Keystrokes:">
            180 days at most. Runs that can appear as ghosts are kept for as long as you allow it.
          </Item>
          <Item label="Emails we sent you:">until you ask us to delete them.</Item>
          <Item label="Everything else:">until you delete your account or ask us to delete it.</Item>
          <Item label="After you delete your account,">
            its data leaves our database at once and our backups within 14 days. Google can take up
            to 180 days to clear your sign-in from its own backups.
          </Item>
        </Section>

        <Section title="where it is">
          <Item label="Singapore:">our server, at Fly.io, and our database, at Supabase.</Item>
          <Item label="United States:">
            sign-in, at Firebase, which also logs network addresses for a few weeks.
          </Item>
          <Item label="Other services we use:">
            Vercel for the pages, Gmail for account emails, GitHub for private backups, Sentry for
            error reports, and Cloudflare Turnstile to keep bots from signing up. Some of them see
            your network address.
          </Item>
        </Section>

        <Section title="cookies and storage">
          <Item label="Two cookies:">
            one keeps you signed in or remembers you as a guest, and one remembers your last test
            mode. Both last up to a year.
          </Item>
          <Item label="Browser storage:">
            your sign-in, and the race you&apos;re in, so you can rejoin it after a reload.
          </Item>
        </Section>

        <Section title="your choices">
          <Item label="Delete your account">in its settings, at any time.</Item>
          <Item label="For anything else, write to">
            <Contact />. You can ask for a copy of your data, a correction, or its deletion, or take
            back your yes to ghosts. If you play as a guest, tell us your guest name and when you
            last played.
          </Item>
        </Section>
      </div>
    </Page>
  );
}
