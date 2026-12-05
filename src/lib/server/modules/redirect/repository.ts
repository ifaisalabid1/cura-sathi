import { eq, sql } from "drizzle-orm";
import { db, type Executor } from "#lib/server/db/index.ts";
import { redirect } from "#lib/server/db/schema/index.ts";

export type Redirect = typeof redirect.$inferSelect;

/** The codes the `redirect_status_code` check allows. */
export type RedirectStatus = 301 | 302 | 307 | 308;

/** Adds a permanent redirect, or points an existing one for the same path somewhere new. */
export async function upsertRedirect(
  fromPath: string,
  toPath: string,
  executor: Executor = db
): Promise<void> {
  await executor
    .insert(redirect)
    .values({ fromPath, toPath })
    .onConflictDoUpdate({ target: redirect.fromPath, set: { toPath, statusCode: 301 } });
}

export async function deleteRedirectFrom(fromPath: string, executor: Executor = db): Promise<void> {
  await executor.delete(redirect).where(eq(redirect.fromPath, fromPath));
}

/** Points every redirect that ends at `oldTarget` to `newTarget`. */
export async function retargetRedirects(
  oldTarget: string,
  newTarget: string,
  executor: Executor = db
): Promise<void> {
  await executor.update(redirect).set({ toPath: newTarget }).where(eq(redirect.toPath, oldTarget));
}

/** Where a moved path now lives, counting the visit. `undefined` when nothing moved from it. */
export async function recordRedirectHit(
  fromPath: string,
  executor: Executor = db
): Promise<{ toPath: string; statusCode: RedirectStatus } | undefined> {
  const [row] = await executor
    .update(redirect)
    // Keep `updatedAt` for staff edits, not visits.
    .set({
      hits: sql`${redirect.hits} + 1`,
      lastHitAt: new Date(),
      updatedAt: sql`${redirect.updatedAt}`
    })
    .where(eq(redirect.fromPath, fromPath))
    .returning({ toPath: redirect.toPath, statusCode: redirect.statusCode });

  return row && { toPath: row.toPath, statusCode: row.statusCode as RedirectStatus };
}
