"use client";

import { ServerUnreachable } from "@/shared/components/ServerUnreachable";
import { useReportError } from "@/shared/monitoring/useReportError";
import "./globals.css";

export default function GlobalError({ error, retry }: { error: unknown; retry: () => void }) {
  useReportError(error);
  return (
    <html lang="en" className="h-full antialiased">
      <body className="flex min-h-full flex-col">
        <ServerUnreachable retry={retry} />
      </body>
    </html>
  );
}
