import { CreateRoomButton } from "./CreateRoomButton";
import { HomeLink } from "./HomeLink";
import { Icon } from "./Icon";
import { LogoMark } from "./LogoMark";

const NAV_ICON =
  "block cursor-pointer rounded-md p-2 text-muted transition hover:text-fg disabled:opacity-50";

export function SiteHeader() {
  return (
    <header className="mx-auto flex h-20 w-full max-w-page items-center gap-2 px-6 pt-5 transition-[opacity,visibility] duration-200 typing:invisible typing:opacity-0">
      <HomeLink className="flex items-center gap-2.5 text-[1.625rem]">
        <LogoMark className="h-4 w-7.5" />
        <span className="-translate-y-0.75">
          <span className="text-accent">combat</span>keys
        </span>
      </HomeLink>
      <nav className="flex items-center gap-2">
        <HomeLink label="Typing test" className={NAV_ICON}>
          <Icon name="keyboard" className="size-5" />
        </HomeLink>
        <CreateRoomButton className={NAV_ICON} />
      </nav>
    </header>
  );
}
