"use client";

import { useEffect, useRef, useState, type ComponentProps } from "react";
import { Icon } from "@/shared/components/Icon";
import { INPUT } from "./form";

type PasswordInputProps = Omit<ComponentProps<"input">, "type" | "className" | "ref">;

export function PasswordInput(props: PasswordInputProps) {
  const input = useRef<HTMLInputElement>(null);
  const [shown, setShown] = useState(false);

  useEffect(() => {
    const form = input.current?.form;
    if (!form) return;
    function hide() {
      if (input.current) input.current.type = "password";
      setShown(false);
    }
    form.addEventListener("submit", hide);
    return () => form.removeEventListener("submit", hide);
  }, []);

  const label = shown ? "Hide password" : "Show password";
  return (
    <div className="relative">
      <input
        ref={input}
        type={shown ? "text" : "password"}
        className={`${INPUT} pr-11`}
        {...props}
      />
      <button
        type="button"
        aria-label={label}
        title={label}
        aria-pressed={shown}
        onMouseDown={(event) => event.preventDefault()}
        onClick={() => setShown((s) => !s)}
        className="absolute inset-y-0 right-0 flex w-11 cursor-pointer items-center justify-center rounded-r-lg text-muted outline-none transition-colors hover:text-fg focus-visible:text-fg"
      >
        <Icon name={shown ? "eye-off" : "eye"} className="size-4.5" />
      </button>
    </div>
  );
}
