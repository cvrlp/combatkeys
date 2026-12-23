import * as Sentry from "@sentry/nextjs";
import { sentryOptions } from "./shared/monitoring/options";

Sentry.init(sentryOptions);
