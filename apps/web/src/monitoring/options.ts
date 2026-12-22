import type { ErrorEvent, ExhaustiveDataCollection } from "@sentry/nextjs";
import { dropRepeats, scrub } from "./scrub";

const dsn = process.env.NEXT_PUBLIC_SENTRY_DSN;
const keepFirst = dropRepeats();

export const sentryOptions = {
  dsn,
  enabled: Boolean(dsn),
  dataCollection: {
    userInfo: false,
    cookies: false,
    httpHeaders: false,
    httpBodies: [],
    urlQueryParams: false,
    graphQL: { document: false, variables: false },
    genAI: { inputs: false, outputs: false },
    mcp: { inputs: false, outputs: false },
    databaseQueryData: false,
    queues: false,
    stackFrameVariables: false,
    frameContextLines: 5,
  } satisfies ExhaustiveDataCollection,
  beforeSend: (event: ErrorEvent) => {
    const kept = keepFirst(event);
    return kept && scrub(kept);
  },
};
