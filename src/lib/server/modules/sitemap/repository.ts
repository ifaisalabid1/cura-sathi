import { asc, count, eq, max } from "drizzle-orm";
import { db, type Executor } from "#lib/server/db/index.ts";
import {
  blogPost,
  city,
  doctor,
  hospital,
  speciality,
  treatment
} from "#lib/server/db/schema/index.ts";

/** Tables with public pages. Each has `slug`, `status` and `updatedAt`. */
export const pageTables = { speciality, treatment, hospital, doctor, city, blogPost };

export type PageTable = keyof typeof pageTables;

export type SitemapEntry = { slug: string; updatedAt: Date };

/** How many published pages of a kind there are, and when the latest one changed. */
export async function summarisePublished(
  kind: PageTable,
  executor: Executor = db
): Promise<{ total: number; lastModified: Date | null }> {
  const table = pageTables[kind];
  const [row] = await executor
    .select({ total: count(), lastModified: max(table.updatedAt) })
    .from(table)
    .where(eq(table.status, "published"));

  return row;
}

/** One chunk of a kind's published pages, in slug order so chunks stay stable. */
export async function listPublished(
  kind: PageTable,
  { limit, offset }: { limit: number; offset: number },
  executor: Executor = db
): Promise<SitemapEntry[]> {
  const table = pageTables[kind];
  return executor
    .select({ slug: table.slug, updatedAt: table.updatedAt })
    .from(table)
    .where(eq(table.status, "published"))
    .orderBy(asc(table.slug))
    .limit(limit)
    .offset(offset);
}
