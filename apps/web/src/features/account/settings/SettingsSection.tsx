import { useId, type ReactNode } from "react";

interface SettingsSectionProps {
  title: string;
  description: string;
  children: ReactNode;
}

export function SettingsSection({ title, description, children }: SettingsSectionProps) {
  const id = useId();
  return (
    <section
      aria-labelledby={id}
      className="grid gap-x-16 gap-y-4 border-b border-line/60 pb-10 md:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]"
    >
      <div>
        <h2 id={id} className="text-fg">
          {title}
        </h2>
        <p className="mt-1.5 text-sm leading-normal text-muted">{description}</p>
      </div>
      <div className="flex max-w-110 min-w-0 flex-col gap-4">{children}</div>
    </section>
  );
}
