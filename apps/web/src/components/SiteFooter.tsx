export function SiteFooter() {
  return (
    <footer className="mx-auto flex h-20 w-full max-w-page items-center justify-between gap-4 px-6 text-xs text-muted transition-[opacity,visibility] duration-200 typing:invisible typing:opacity-0">
      <p>
        <kbd className="rounded bg-panel px-1.5 py-0.5 font-sans text-fg">esc</kbd> new passage
      </p>
      <a href="https://github.com/cvrlp/combatkeys" className="hover:text-fg">
        github
      </a>
    </footer>
  );
}
