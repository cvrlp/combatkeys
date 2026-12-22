"use client";

import { ServerUnreachable } from "@/components/ServerUnreachable";
import { useReportError } from "@/monitoring/useReportError";

export default function ErrorPage({ error, retry }: { error: unknown; retry: () => void }) {
  useReportError(error);
  return <ServerUnreachable retry={retry} />;
}
