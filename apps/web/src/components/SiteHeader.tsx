import { CreateRoomButton } from "./CreateRoomButton";
import { HomeLink } from "./HomeLink";
import { Icon } from "./Icon";
import { LogoMark } from "./LogoMark";

const NAV_ICON =
  "block cursor-pointer rounded-md p-2 text-muted transition hover:text-fg disabled:opacity-50";

export function SiteHeader() {
  return (
    <header className="mx-auto flex h-20 w-full max-w-page items-center gap-2 px-6 pt-5 transition-[opacity,visibility] duration-200 typing:invisible typing:opacity-0">
      <HomeLink className="flex items-center gap-2.5 text-2xl font-bold sm:text-[2rem]">
        <LogoMark className="size-10" />
        <span>
          <span className="text-accent">combat</span>keys
        </span>
      </HomeLink>
      <nav className="mt-0.5 flex items-center gap-2 sm:mt-1.5">
        <HomeLink label="Typing test" className={NAV_ICON}>
          <Icon name="keyboard" className="size-5" />
        </HomeLink>
        <CreateRoomButton className={NAV_ICON} />
      </nav>
    </header>
  );
}
