"use client";

import { useEffect, useState, type ReactNode } from "react";
import { Alert, Connecting } from "@/shared/components/Notice";
import { getPlayer } from "./session";

export function PlayerGate({ children }: { children: ReactNode }) {
  const [entry, setEntry] = useState<"checking" | "ready" | "failed">("checking");

  useEffect(() => {
    getPlayer().then(
      () => setEntry("ready"),
      () => setEntry("failed"),
    );
  }, []);

  switch (entry) {
    case "checking":
      return <Connecting />;
    case "failed":
      return <Alert>Couldn&apos;t connect. Reload the page to try again.</Alert>;
    case "ready":
      return children;
  }
}
