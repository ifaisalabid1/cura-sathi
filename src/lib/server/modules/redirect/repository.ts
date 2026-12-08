import { desc, eq, ilike, or, sql } from "drizzle-orm";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import { redirect } from "#lib/server/db/schema/index.ts";
import { containsPattern, PAGE_SIZE, type Page } from "../shared/listing.ts";

export type Redirect = typeof redirect.$inferSelect;
type RedirectValues = typeof redirect.$inferInsert;

export type RedirectStatus = Redirect["statusCode"];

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

  return row;
}

export async function insertRedirect(
  values: RedirectValues,
  executor: Executor = db
): Promise<Redirect> {
  const [row] = await executor.insert(redirect).values(values).returning();
  return row;
}

/** Updates a redirect that exists: lock it with `findRedirectForUpdate` first. */
export async function updateRedirectById(
  id: string,
  values: Partial<RedirectValues>,
  executor: Executor = db
): Promise<Redirect> {
  const [row] = await executor.update(redirect).set(values).where(eq(redirect.id, id)).returning();
  return row;
}

export async function deleteRedirectById(id: string, executor: Executor = db): Promise<void> {
  await executor.delete(redirect).where(eq(redirect.id, id));
}

export async function findRedirectById(
  id: string,
  executor: Executor = db
): Promise<Redirect | undefined> {
  return executor.query.redirect.findFirst({ where: eq(redirect.id, id) });
}

export async function findRedirectForUpdate(
  id: string,
  tx: Transaction
): Promise<Redirect | undefined> {
  const [row] = await tx.select().from(redirect).where(eq(redirect.id, id)).for("update");
  return row;
}

export async function findRedirectFrom(
  fromPath: string,
  executor: Executor = db
): Promise<Redirect | undefined> {
  return executor.query.redirect.findFirst({ where: eq(redirect.fromPath, fromPath) });
}

/** Newest changes first. The search matches either address. */
export async function listRedirects(
  { q, page }: { q: string; page: number },
  executor: Executor = db
): Promise<Page<Redirect>> {
  const pattern = containsPattern(q);
  const where = q
    ? or(ilike(redirect.fromPath, pattern), ilike(redirect.toPath, pattern))
    : undefined;

  const [items, total] = await Promise.all([
    executor
      .select()
      .from(redirect)
      .where(where)
      .orderBy(desc(redirect.updatedAt))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(redirect, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}
