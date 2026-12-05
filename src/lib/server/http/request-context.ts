import type { Handle } from "@sveltejs/kit/hooks";
import { logger } from "#lib/server/logger.ts";
import { withHeaders } from "./headers.ts";

/**
 * Gives every request an id and a child logger, and writes one access log line.
 * Runs first so later hooks and `handleError` can use `event.locals.log`.
 */
export const requestContext: Handle = async ({ event, resolve }) => {
  const startedAt = performance.now();
  const requestId = Bun.randomUUIDv7();

  event.locals.requestId = requestId;
  event.locals.log = logger.child({ requestId });

  const response = await resolve(event);

  event.locals.log.info(
    {
      method: event.request.method,
      path: event.url.pathname,
      route: event.route.id,
      status: response.status,
      durationMs: Math.round(performance.now() - startedAt)
    },
    "request completed"
  );

  return withHeaders(response, { "x-request-id": requestId });
};
