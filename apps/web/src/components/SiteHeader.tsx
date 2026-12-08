import { HomeLink } from "./HomeLink";
import { LogoMark } from "./LogoMark";

export function SiteHeader() {
  return (
    <header className="mx-auto flex h-20 w-full max-w-page items-center px-6 pt-5 transition-[opacity,visibility] duration-200 typing:invisible typing:opacity-0">
      <HomeLink className="flex items-center gap-2.5 text-[2rem] font-bold">
        <LogoMark className="size-10" />
        <span>
          <span className="text-accent">combat</span>keys
        </span>
      </HomeLink>
    </header>
  );
}
