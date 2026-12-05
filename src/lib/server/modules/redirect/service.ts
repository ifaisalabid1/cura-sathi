import type { Executor } from "#lib/server/db/index.ts";
import {
  deleteRedirectFrom,
  recordRedirectHit,
  retargetRedirects,
  upsertRedirect,
  type RedirectStatus
} from "./repository.ts";

export type { RedirectStatus };

/**
 * Keeps an old public URL working after its page moves, so search rankings and
 * shared links carry over. Run it in the transaction that changes the slug.
 */
export async function redirectMovedPage(
  fromPath: string,
  toPath: string,
  executor: Executor
): Promise<void> {
  // The new URL is live: drop any redirect that would send it elsewhere (e.g. a rename back).
  await deleteRedirectFrom(toPath, executor);
  // Older URLs of this page go straight to the new one, never through a chain.
  await retargetRedirects(fromPath, toPath, executor);
  await upsertRedirect(fromPath, toPath, executor);
}

/** The new location of a page that moved from `path`, if it did. */
export function findMovedPage(path: string) {
  return recordRedirectHit(path);
}
