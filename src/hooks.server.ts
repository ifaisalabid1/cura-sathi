import type { HandleServerError, ServerInit } from "@sveltejs/kit/hooks";
import { sequence } from "@sveltejs/kit/hooks";
import { building, dev } from "$app/env";
import { mailer } from "#lib/server/email/transport.ts";
import { startJobs, stopJobs } from "#lib/server/jobs/index.ts";
import { logger } from "#lib/server/logger.ts";
import { adminGuard, authentication } from "#lib/server/http/authentication.ts";
import { requestContext } from "#lib/server/http/request-context.ts";
import { securityHeaders } from "#lib/server/http/security-headers.ts";
import { searchEngines } from "#lib/server/http/seo.ts";

/** In dev, editing server code re-runs `init` with fresh modules: remember how to stop the old workers. */
const devState = globalThis as { stopPreviousJobs?: () => Promise<void> };

export const init: ServerInit = async () => {
  // `vite build` runs the server to analyse and prerender; jobs must not start there.
  if (building) return;

  if (dev) {
    await devState.stopPreviousJobs?.();
    devState.stopPreviousJobs = stopJobs;
  } else {
    // adapter-bun emits this after in-flight requests finish. Workers finish their jobs first,
    // then the pooled SMTP connections close; open sockets would keep the process alive.
    process.once("sveltekit:shutdown", () => void stopJobs().then(() => mailer.close()));
  }

  await startJobs();
};

export const handle = sequence(
  requestContext,
  securityHeaders,
  searchEngines,
  authentication,
  adminGuard
);

export const handleError: HandleServerError = ({ kind, error, event }) => {
  // `app` errors come from `error(...)` and `framework` errors (404, 405…) are safe to show as-is.
  if (kind !== "unknown") return error;

  const log = event.locals.log ?? logger;
  log.error({ err: error, path: event.url.pathname }, "unhandled error");

  return {
    message: "Something went wrong. Please try again.",
    errorId: event.locals.requestId
  };
};
