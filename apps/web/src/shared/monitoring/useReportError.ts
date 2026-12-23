"use client";

import * as Sentry from "@sentry/nextjs";
import { useEffect } from "react";

export function useReportError(error: unknown) {
  useEffect(() => {
    const fromServer = typeof error === "object" && error !== null && "digest" in error;
    if (!fromServer) {
      Sentry.captureException(error);
    }
  }, [error]);
}
