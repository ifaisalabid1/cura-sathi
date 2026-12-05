import { and, eq, inArray, lt, notExists } from "drizzle-orm";
import { db, type Executor } from "#lib/server/db/index.ts";
import { enquiryAttachment, media } from "#lib/server/db/schema/index.ts";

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

/** Private documents not attached to any enquiry, uploaded before `olderThan`. */
export async function findOrphanedDocuments(
  olderThan: Date,
  limit: number,
  executor: Executor = db
): Promise<Media[]> {
  return executor
    .select()
    .from(media)
    .where(
      and(
        eq(media.visibility, "private"),
        lt(media.createdAt, olderThan),
        notExists(
          executor.select().from(enquiryAttachment).where(eq(enquiryAttachment.mediaId, media.id))
        )
      )
    )
    .limit(limit);
}

/** The ids, out of those given, that belong to public images. */
export async function findPublicMediaIds(
  ids: string[],
  executor: Executor = db
): Promise<string[]> {
  const rows = await executor
    .select({ id: media.id })
    .from(media)
    .where(and(inArray(media.id, ids), eq(media.visibility, "public")));

  return rows.map((row) => row.id);
}
