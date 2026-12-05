import { eq } from "drizzle-orm";
import { db, type Executor } from "#lib/server/db/index.ts";
import { media } from "#lib/server/db/schema/index.ts";

export type Media = typeof media.$inferSelect;
export type NewMedia = typeof media.$inferInsert;

export async function insertMedia(values: NewMedia, executor: Executor = db): Promise<Media> {
  const [row] = await executor.insert(media).values(values).returning();
  return row;
}

export async function findMediaById(
  id: string,
  executor: Executor = db
): Promise<Media | undefined> {
  return executor.query.media.findFirst({ where: eq(media.id, id) });
}

export async function deleteMediaById(
  id: string,
  executor: Executor = db
): Promise<Media | undefined> {
  const [row] = await executor.delete(media).where(eq(media.id, id)).returning();
  return row;
}
