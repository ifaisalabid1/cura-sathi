import { and, desc, eq, ilike, inArray, lt, notExists, or, sql, type SQL } from "drizzle-orm";
import type { AnyPgColumn, PgTable } from "drizzle-orm/pg-core";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import {
  blogPost,
  city,
  doctor,
  enquiryAttachment,
  hospital,
  hospitalImage,
  media,
  speciality,
  testimonial,
  treatment,
  user
} from "#lib/server/db/schema/index.ts";
import { containsPattern, PAGE_SIZE, type Page } from "../shared/listing.ts";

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

/** The public images among the ids given. Ids of other files or of nothing are left out. */
export async function findPublicImagesByIds(
  ids: string[],
  executor: Executor = db
): Promise<Media[]> {
  return executor
    .select()
    .from(media)
    .where(and(inArray(media.id, ids), eq(media.visibility, "public")));
}

/** Public images, newest first. The search matches the alt text or file name. */
export async function listPublicImages(
  { q, page }: { q: string; page: number },
  executor: Executor = db
): Promise<Page<Media>> {
  const pattern = containsPattern(q);
  const where = and(
    eq(media.visibility, "public"),
    q ? or(ilike(media.alt, pattern), ilike(media.originalName, pattern)) : undefined
  );

  const [items, total] = await Promise.all([
    executor
      .select()
      .from(media)
      .where(where)
      .orderBy(desc(media.createdAt))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(media, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}

export type PublicImage = Media & {
  /** `null` once the staff member's account is deleted, or for older uploads. */
  uploadedBy: string | null;
};

export async function findPublicImage(
  id: string,
  executor: Executor = db
): Promise<PublicImage | undefined> {
  const [row] = await executor
    .select({ media, uploadedBy: user.name })
    .from(media)
    .leftJoin(user, eq(user.id, media.uploadedById))
    .where(and(eq(media.id, id), eq(media.visibility, "public")));

  return row && { ...row.media, uploadedBy: row.uploadedBy };
}

export async function findPublicImageForUpdate(
  id: string,
  tx: Transaction
): Promise<Media | undefined> {
  const [row] = await tx
    .select()
    .from(media)
    .where(and(eq(media.id, id), eq(media.visibility, "public")))
    .for("update");
  return row;
}

/** Updates a file that exists: lock it with `findPublicImageForUpdate` first. */
export async function updateMediaById(
  id: string,
  values: Pick<Partial<NewMedia>, "alt">,
  executor: Executor = db
): Promise<Media> {
  const [row] = await executor.update(media).set(values).where(eq(media.id, id)).returning();
  return row;
}

/** A record that shows an image, and where on it. `type` matches the audit log's. */
export type ImageUse = { type: string; id: string; name: string; place: string };

/** A kind of record that can show images: its image columns by place, and its page text. */
type ImageSource = {
  type: string;
  table: PgTable;
  id: AnyPgColumn;
  name: AnyPgColumn;
  images: Record<string, AnyPgColumn>;
  content?: AnyPgColumn;
};

const HOSPITAL: ImageSource = {
  type: "hospital",
  table: hospital,
  id: hospital.id,
  name: hospital.name,
  images: { Logo: hospital.logoId, "Cover image": hospital.coverImageId },
  content: hospital.content
};

/** Add new image columns here, so the library knows where each image is shown. */
const IMAGE_SOURCES: ImageSource[] = [
  {
    type: "speciality",
    table: speciality,
    id: speciality.id,
    name: speciality.name,
    images: { Image: speciality.imageId },
    content: speciality.content
  },
  {
    type: "treatment",
    table: treatment,
    id: treatment.id,
    name: treatment.name,
    images: { Image: treatment.imageId },
    content: treatment.content
  },
  {
    type: "city",
    table: city,
    id: city.id,
    name: city.name,
    images: { Image: city.imageId },
    content: city.content
  },
  HOSPITAL,
  {
    type: "doctor",
    table: doctor,
    id: doctor.id,
    name: doctor.name,
    images: { Photo: doctor.photoId },
    content: doctor.content
  },
  {
    type: "blog_post",
    table: blogPost,
    id: blogPost.id,
    name: blogPost.title,
    images: { "Cover image": blogPost.coverImageId },
    content: blogPost.content
  },
  {
    type: "testimonial",
    table: testimonial,
    id: testimonial.id,
    name: testimonial.patientName,
    images: { Photo: testimonial.photoId }
  }
];

/** One part of the union: `select 'hospital', id, name, 'Logo' from hospital where …`. */
function usePart({ type, table, id, name }: ImageSource, place: string, where: SQL): SQL {
  return sql`select ${type}::text as type, ${id} as id, ${name} as name, ${place}::text as place from ${table} where ${where}`;
}

/**
 * Everywhere an image appears: as a record's image, in a hospital's gallery, or inside
 * a page's text, found by its file name in the stored document.
 */
export async function findImageUses(image: Media, executor: Executor = db): Promise<ImageUse[]> {
  const parts = IMAGE_SOURCES.flatMap((source) => [
    ...Object.entries(source.images).map(([place, column]) =>
      usePart(source, place, sql`${column} = ${image.id}`)
    ),
    ...(source.content
      ? [usePart(source, "Page text", sql`strpos(${source.content}::text, ${image.key}) > 0`)]
      : [])
  ]);
  parts.push(
    usePart(
      HOSPITAL,
      "Gallery",
      sql`${hospital.id} in (select ${hospitalImage.hospitalId} from ${hospitalImage} where ${hospitalImage.mediaId} = ${image.id})`
    )
  );

  const result = await executor.execute<ImageUse>(
    sql`${sql.join(parts, sql` union all `)} order by type, name, place`
  );
  return result.rows;
}
