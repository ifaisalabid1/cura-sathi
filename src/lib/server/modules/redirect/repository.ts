import { eq } from "drizzle-orm";
import { db, type Executor } from "#lib/server/db/index.ts";
import { redirect } from "#lib/server/db/schema/index.ts";

export type Redirect = typeof redirect.$inferSelect;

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
