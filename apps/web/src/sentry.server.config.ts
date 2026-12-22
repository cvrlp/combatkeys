import * as Sentry from "@sentry/nextjs";
import { sentryOptions } from "@/monitoring/options";

Sentry.init(sentryOptions);
