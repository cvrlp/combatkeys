import { Suspense } from "react";
import { KeyHints } from "./KeyHints";

export function SiteFooter() {
  return (
    <footer className="mx-auto flex h-20 w-full max-w-page items-center justify-between gap-4 px-6 text-xs text-muted transition-[opacity,visibility] duration-200 typing:invisible typing:opacity-0">
      <Suspense>
        <KeyHints />
      </Suspense>
      <a href="https://github.com/cvrlp/combatkeys" className="ml-auto hover:text-fg">
        github
      </a>
    </footer>
  );
}
