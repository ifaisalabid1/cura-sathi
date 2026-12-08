import { error } from "@sveltejs/kit";
import slugify from "@sindresorhus/slugify";
import type {
  ImageDetailsInput,
  LibraryImage,
  LibraryPage,
  UploadImageInput
} from "#lib/media-library.ts";
import type { Permissions } from "#lib/permissions.ts";
import { db, type Executor } from "#lib/server/db/index.ts";
import { isStillReferenced } from "#lib/server/db/errors.ts";
import { ValidationError } from "#lib/server/errors.ts";
import { logger } from "#lib/server/logger.ts";
import { buckets, type Visibility } from "#lib/server/storage.ts";
import { changesBetween, recordAudit } from "../audit/service.ts";
import { authorize, type Actor } from "../shared/actor.ts";
import type { ListQuery } from "../shared/listing.ts";
import { inspectFile, type InspectedFile } from "./inspect.ts";
import {
  deleteMediaById,
  findImageUses,
  findOrphanedDocuments,
  findPublicImage,
  findPublicImageForUpdate,
  findPublicImagesByIds,
  findPublicMediaIds,
  insertMedia,
  listPublicImages,
  updateMediaById,
  type ImageUse,
  type Media,
  type PublicImage
} from "./repository.ts";

const ENTITY = "media";

/** The image library is for staff who edit the website. */
const LIBRARY = { media: ["upload"], content: ["update"] } satisfies Permissions;

export type { ImageUse, Media, PublicImage };

/** Just what the picker needs: no file names or uploader. */
export const toLibraryImage = ({ id, key, alt, width, height }: Media): LibraryImage => ({
  id,
  key,
  alt,
  width,
  height
});

/** What the audit log keeps of an image: enough to recognise it. */
const recorded = ({ alt, originalName, key }: Media) => ({ alt, originalName, key });

/** `2026/12` — groups objects by upload month so buckets stay browsable. */
function monthPrefix(date = new Date()): string {
  return `${date.getUTCFullYear()}/${String(date.getUTCMonth() + 1).padStart(2, "0")}`;
}

function randomSuffix(): string {
  return Buffer.from(crypto.getRandomValues(new Uint8Array(6)))
    .toString("base64url")
    .toLowerCase();
}

/** Readable, SEO-friendly key for public images: `images/2026/12/apollo-hospital-delhi-x1y2z3.webp`. */
function publicImageKey(name: string, extension: string): string {
  const base = slugify(name).slice(0, 60).replace(/-+$/, "") || "image";
  return `images/${monthPrefix()}/${base}-${randomSuffix()}.${extension}`;
}

/** Opaque key for patient documents: nothing about the patient or file name leaks into it. */
function privateDocumentKey(extension: string): string {
  return `documents/${monthPrefix()}/${Bun.randomUUIDv7()}.${extension}`;
}

/** Writes the object, then records it. If recording fails, the object is removed again. */
async function store(
  visibility: Visibility,
  key: string,
  file: InspectedFile,
  extra: { alt?: string | null; uploadedById: string | null }
): Promise<Media> {
  await buckets[visibility].write(key, file.bytes, { type: file.mimeType });

  try {
    return await insertMedia({
      visibility,
      key,
      mimeType: file.mimeType,
      sizeBytes: file.sizeBytes,
      width: file.width,
      height: file.height,
      originalName: file.originalName,
      ...extra
    });
  } catch (err) {
    await buckets[visibility].delete(key);
    throw err;
  }
}

/** Uploads a public image (hospital photo, doctor portrait, blog cover…). */
export async function uploadImage(
  file: File,
  { alt, uploadedById }: { alt: string; uploadedById: string | null }
): Promise<Media> {
  const inspected = await inspectFile(file, "image");
  const key = publicImageKey(
    alt || inspected.originalName.replace(/\.[^.]+$/, ""),
    inspected.extension
  );

  return store("public", key, inspected, { alt, uploadedById });
}

/** Uploads a private patient document (medical report, scan, prescription). */
export async function uploadDocument(
  file: File,
  { uploadedById }: { uploadedById: string | null }
): Promise<Media> {
  const inspected = await inspectFile(file, "document");

  return store("private", privateDocumentKey(inspected.extension), inspected, { uploadedById });
}

/**
 * Removes the record first (references to it are cleared by `on delete set null`),
 * then the object. A leftover object is harmless; a record without its object is not.
 */
export async function deleteMedia(id: string): Promise<void> {
  let deleted: Media | undefined;

  try {
    deleted = await deleteMediaById(id);
  } catch (err) {
    if (isStillReferenced(err)) {
      throw new ValidationError("This file is attached to an enquiry and cannot be deleted.");
    }
    throw err;
  }

  if (!deleted) return;

  try {
    await buckets[deleted.visibility].delete(deleted.key);
  } catch (err) {
    logger.warn({ err, key: deleted.key }, "media object left in bucket after record was deleted");
  }
}

/** A short-lived link for staff to download a private document. */
export function documentDownloadUrl(item: Media, expiresInSeconds = 300): string {
  if (item.visibility !== "private")
    throw new Error("Public media is served from the media domain.");

  const filename = (item.originalName ?? `document-${item.id}`).replace(/["\\\r\n]/g, "");

  return buckets.private.presign(item.key, {
    expiresIn: expiresInSeconds,
    contentDisposition: `attachment; filename="${filename}"`
  });
}

/**
 * Deletes patient documents that never got attached to an enquiry (an upload
 * whose form failed afterwards) or whose enquiry was deleted. Waits a day first
 * so in-flight submissions are never touched.
 */
export async function purgeOrphanedDocuments(batchSize = 100): Promise<number> {
  const olderThan = new Date(Date.now() - 24 * 60 * 60 * 1000);
  let removed = 0;

  for (;;) {
    const orphans = await findOrphanedDocuments(olderThan, batchSize);
    for (const item of orphans) await deleteMedia(item.id);
    removed += orphans.length;
    if (orphans.length < batchSize) return removed;
  }
}

/**
 * Checks that the media chosen for each field are public images. A private patient
 * document must never end up on a public page, even through a tampered form.
 */
export async function assertPublicImages(
  fields: Record<string, string | string[] | null>,
  executor: Executor = db
): Promise<void> {
  const chosen = Object.entries(fields).map(([field, value]): [string, string[]] => [
    field,
    value === null ? [] : typeof value === "string" ? [value] : value
  ]);
  const ids = [...new Set(chosen.flatMap(([, list]) => list))];
  if (ids.length === 0) return;

  const found = new Set(await findPublicMediaIds(ids, executor));
  for (const [field, list] of chosen) {
    if (list.some((id) => !found.has(id))) {
      throw new ValidationError("Choose an image from the media library.", field);
    }
  }
}

export function getImages(actor: Actor, { q, page }: ListQuery) {
  authorize(actor, LIBRARY);
  return listPublicImages({ q, page });
}

/** A page of the library for the picker. */
export async function getLibraryPage(actor: Actor, query: ListQuery): Promise<LibraryPage> {
  const found = await getImages(actor, query);
  return { ...found, items: found.items.map(toLibraryImage) };
}

/** The images fields have chosen, to show them. Missing ones are left out. */
export async function getLibraryImages(actor: Actor, ids: string[]): Promise<LibraryImage[]> {
  authorize(actor, LIBRARY);
  return (await findPublicImagesByIds(ids)).map(toLibraryImage);
}

/** An image and the pages it appears on. */
export async function getImage(
  actor: Actor,
  id: string
): Promise<{ image: PublicImage; uses: ImageUse[] }> {
  authorize(actor, LIBRARY);

  const image = await findPublicImage(id);
  if (!image) error(404, "Image not found.");

  return { image, uses: await findImageUses(image) };
}

export async function uploadLibraryImage(
  actor: Actor,
  { file, alt }: UploadImageInput
): Promise<Media> {
  authorize(actor, LIBRARY);

  let created: Media;
  try {
    created = await uploadImage(file, { alt, uploadedById: actor.id });
  } catch (err) {
    // A wrong type or size is about the file: show it next to the file field.
    if (err instanceof ValidationError && !err.field) {
      throw new ValidationError(err.message, "file");
    }
    throw err;
  }

  await recordAudit(db, actor, {
    action: `${ENTITY}.create`,
    entityType: ENTITY,
    entityId: created.id,
    changes: changesBetween({}, recorded(created))
  });

  return created;
}

/**
 * Its alt text. Images already placed inside page text keep the alt text they were
 * inserted with: edit those in the page.
 */
export async function updateImage(
  actor: Actor,
  id: string,
  input: ImageDetailsInput
): Promise<Media> {
  authorize(actor, LIBRARY);

  return db.transaction(async (tx) => {
    const before = await findPublicImageForUpdate(id, tx);
    if (!before) error(404, "Image not found.");

    const after = await updateMediaById(id, input, tx);
    const changes = changesBetween(recorded(before), recorded(after));
    if (Object.keys(changes).length > 0) {
      await recordAudit(tx, actor, {
        action: `${ENTITY}.update`,
        entityType: ENTITY,
        entityId: id,
        changes
      });
    }

    return after;
  });
}

/** Only images no page shows can go: deleting one in use would leave a gap or a broken image. */
export async function deleteImage(actor: Actor, id: string): Promise<void> {
  authorize(actor, { media: ["delete"] });

  const image = await findPublicImage(id);
  if (!image) return;

  if ((await findImageUses(image)).length > 0) {
    throw new ValidationError(
      "The website still shows it. Remove it from the pages under “Used on” first."
    );
  }

  await deleteMedia(id);
  await recordAudit(db, actor, {
    action: `${ENTITY}.delete`,
    entityType: ENTITY,
    entityId: id,
    changes: changesBetween(recorded(image), {})
  });
}
