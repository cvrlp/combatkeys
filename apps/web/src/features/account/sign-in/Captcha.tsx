"use client";

import { useEffect, useEffectEvent, useRef, useState } from "react";

interface Turnstile {
  render(container: HTMLElement, options: Record<string, unknown>): string;
  remove(widgetId: string): void;
}

declare global {
  interface Window {
    turnstile?: Turnstile;
  }
}

const SCRIPT = "https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit";
const SITE_KEY = process.env.NEXT_PUBLIC_TURNSTILE_SITE_KEY ?? "";

let loading: Promise<Turnstile> | null = null;

function loadTurnstile(): Promise<Turnstile> {
  loading ??= new Promise<Turnstile>((resolve, reject) => {
    const script = document.createElement("script");
    script.src = SCRIPT;
    script.async = true;
    script.onload = () =>
      window.turnstile ? resolve(window.turnstile) : reject(new Error("Turnstile didn't start"));
    script.onerror = () => {
      script.remove();
      reject(new Error("Turnstile didn't load"));
    };
    document.head.append(script);
  }).catch((error: unknown) => {
    loading = null;
    throw error;
  });
  return loading;
}

function Captcha({ onToken }: { onToken: (token: string | null) => void }) {
  const box = useRef<HTMLDivElement>(null);
  const [solved, setSolved] = useState(false);
  const report = useEffectEvent((token: string | null) => {
    setSolved(token !== null);
    onToken(token);
  });

  useEffect(() => {
    let widget: string | null = null;
    let gone = false;
    loadTurnstile().then(
      (turnstile) => {
        if (gone || !box.current) return;
        widget = turnstile.render(box.current, {
          sitekey: SITE_KEY,
          appearance: "interaction-only",
          theme: "dark",
          callback: (token: string) => report(token),
          "expired-callback": () => report(null),
          "error-callback": () => report(null),
        });
      },
      () => report(null),
    );
    return () => {
      gone = true;
      if (widget) window.turnstile?.remove(widget);
    };
  }, []);

  return (
    <div
      ref={box}
      data-testid="captcha"
      data-solved={solved ? "true" : "false"}
      className="flex justify-center empty:hidden"
    />
  );
}

export function useCaptcha() {
  const [token, setToken] = useState<string | null>(null);
  const [round, setRound] = useState(0);
  return {
    token,
    reset() {
      setToken(null);
      setRound((r) => r + 1);
    },
    box: <Captcha key={round} onToken={setToken} />,
  };
}
