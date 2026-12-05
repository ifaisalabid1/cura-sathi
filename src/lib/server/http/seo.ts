import { error, redirect } from "@sveltejs/kit";
import type { Handle } from "@sveltejs/kit/hooks";
import { findMovedPage } from "#lib/server/modules/redirect/service.ts";
import { withHeaders } from "./headers.ts";
import { ADMIN, isWithin } from "#lib/admin-paths.ts";

/**
 * Ends a public page's `load` when its record isn't found: redirects if the page moved,
 * otherwise 404. Doing this in `load` makes client-side navigation follow the move too.
 */
export async function movedOrNotFound(url: URL, message = "Page not found."): Promise<never> {
  const moved = await findMovedPage(url.pathname);
  if (moved) redirect(moved.statusCode, moved.toPath + url.search);

  error(404, message);
}

/**
 * Keeps the admin out of search results, and redirects URLs that match no route at all,
 * e.g. pages of an older URL scheme. Looked up only after a 404, so live pages never wait.
 */
export const searchEngines: Handle = async ({ event, resolve }) => {
  const response = await resolve(event);
  // Not `search`: reading it throws on prerendered pages.
  const { pathname } = event.url;

  if (isWithin(pathname, ADMIN)) {
    return withHeaders(response, { "x-robots-tag": "noindex, nofollow" });
  }

  const { method } = event.request;
  const unmatched = response.status === 404 && event.route.id === null;
  if (!unmatched || (method !== "GET" && method !== "HEAD")) return response;

  const moved = await findMovedPage(pathname);
  if (!moved) return response;

  redirect(moved.statusCode, moved.toPath + event.url.search);
};
