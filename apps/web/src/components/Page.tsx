import { ViewTransition, type ReactNode } from "react";

export function Page({ title, children }: { title?: string; children: ReactNode }) {
  return (
    <ViewTransition enter="page-in" exit="page-out" default="none">
      <main className="mx-auto flex w-full max-w-page flex-1 flex-col items-center justify-center px-6">
        {title && <h1 className="sr-only">{title}</h1>}
        {children}
      </main>
    </ViewTransition>
  );
}
