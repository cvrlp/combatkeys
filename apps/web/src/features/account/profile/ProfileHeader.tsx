import type { Profile } from "@/shared/api/client";
import { Icon } from "@/shared/components/Icon";
import { LocalDate } from "@/shared/components/LocalDate";
import { Readout } from "@/shared/components/Readout";
import { formatDuration, percent } from "@/shared/lib/format";
import { RacePanel } from "@/shared/ranks/RacePanel";

interface ProfileLink {
  href: string;
  label: string;
}

function websiteLabel(website: string): string {
  const url = new URL(website);
  const path = url.pathname.replace(/\/+$/, "");
  return url.host + path;
}

function linksOf(profile: Profile): ProfileLink[] {
  const links: ProfileLink[] = [];
  if (profile.github) {
    links.push({ href: `https://github.com/${profile.github}`, label: `github.com/${profile.github}` });
  }
  if (profile.x) links.push({ href: `https://x.com/${profile.x}`, label: `x.com/${profile.x}` });
  if (profile.website) links.push({ href: profile.website, label: websiteLabel(profile.website) });
  return links;
}

function lastTests(tests: number): string {
  return tests === 1 ? "last test" : `last ${tests} tests`;
}

export function ProfileHeader({ profile, mine }: { profile: Profile; mine?: boolean }) {
  const links = linksOf(profile);
  return (
    <div className="flex flex-col gap-8">
      <div
        data-testid="profile-header"
        className="flex flex-wrap items-start justify-between gap-x-16 gap-y-6"
      >
        <div className="min-w-0 max-w-150 flex-[1_1_420px]">
          <h2 className="text-4xl break-words text-accent">{profile.name}</h2>
          <p className="mt-1 text-sm text-muted">
            joined <LocalDate date={profile.createdAt} format="long" />
          </p>
          {profile.bio && (
            <p className="mt-4 leading-normal break-words whitespace-pre-line">{profile.bio}</p>
          )}
          {links.length > 0 && (
            <ul aria-label="Links" className="mt-3.5 flex flex-wrap gap-x-6 gap-y-2 text-sm">
              {links.map((link) => (
                <li key={link.href} className="min-w-0">
                  <a
                    href={link.href}
                    target="_blank"
                    rel="nofollow ugc noopener"
                    className="inline-flex max-w-full items-center gap-1.5 text-accent transition-colors hover:text-fg"
                  >
                    <Icon name="link" className="size-4 shrink-0" />
                    <span className="truncate">{link.label}</span>
                  </a>
                </li>
              ))}
            </ul>
          )}
        </div>
        <dl className="grid grid-cols-2 gap-x-16 gap-y-5">
          <Readout label="tests completed" value={profile.testsCompleted.toLocaleString("en-GB")} />
          <Readout label="time typing" value={formatDuration(profile.secondsTyping)} />
          {profile.recent && (
            <>
              <Readout
                label={`wpm, ${lastTests(profile.recent.tests)}`}
                value={Math.round(profile.recent.wpm)}
              />
              <Readout
                label={`accuracy, ${lastTests(profile.recent.tests)}`}
                value={percent(profile.recent.accuracy)}
              />
            </>
          )}
        </dl>
      </div>
      <RacePanel race={profile.race} mine={mine} />
    </div>
  );
}
