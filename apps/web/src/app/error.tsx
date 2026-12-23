"use client";

import { ServerUnreachable } from "@/shared/components/ServerUnreachable";
import { useReportError } from "@/shared/monitoring/useReportError";

export default function ErrorPage({ error, retry }: { error: unknown; retry: () => void }) {
  useReportError(error);
  return <ServerUnreachable retry={retry} />;
}
