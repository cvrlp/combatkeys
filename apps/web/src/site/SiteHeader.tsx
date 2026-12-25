import Link from "next/link";
import { Icon } from "@/shared/components/Icon";
import { AccountLink } from "./AccountLink";
import { LogoMark } from "./LogoMark";
import { NavLink } from "./NavLink";

const NAV_ICON =
  "block cursor-pointer rounded-md p-2 text-muted transition hover:text-fg";

export function SiteHeader() {
  return (
    <header className="mx-auto flex h-20 w-full max-w-page items-center gap-2 px-6 pt-5 max-[22rem]:gap-0 transition-[opacity,visibility] duration-200 typing:invisible typing:opacity-0">
      <NavLink href="/" className="flex items-center gap-2.5 text-[1.625rem]">
        <LogoMark className="h-4 w-7.5" />
        <span className="-translate-y-0.75 max-[26rem]:sr-only">
          <span className="text-accent">combat</span>keys
        </span>
      </NavLink>
      <nav className="flex items-center gap-2 max-[22rem]:gap-0">
        <NavLink href="/" label="Typing test" className={NAV_ICON}>
          <Icon name="keyboard" className="size-5" />
        </NavLink>
        <NavLink href="/race" label="Quick race" className={NAV_ICON}>
          <Icon name="flag" className="size-5" />
        </NavLink>
        <NavLink href="/race/friend" label="Race a friend" className={NAV_ICON}>
          <Icon name="people" className="size-5" />
        </NavLink>
        <Link href="/leaderboards" aria-label="Leaderboards" title="Leaderboards" className={NAV_ICON}>
          <Icon name="crown" className="size-5" />
        </Link>
      </nav>
      <AccountLink />
    </header>
  );
}
