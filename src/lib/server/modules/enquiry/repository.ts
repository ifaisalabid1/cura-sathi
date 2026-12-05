import { and, eq } from "drizzle-orm";
import { db, type Executor } from "#lib/server/db/index.ts";
import {
  doctor,
  enquiry,
  enquiryAttachment,
  hospital,
  treatment
} from "#lib/server/db/schema/index.ts";

export type Enquiry = typeof enquiry.$inferSelect;
export type NewEnquiry = typeof enquiry.$inferInsert;

export async function insertEnquiry(values: NewEnquiry, executor: Executor = db): Promise<Enquiry> {
  const [row] = await executor.insert(enquiry).values(values).returning();
  return row;
}

export async function insertAttachments(
  enquiryId: string,
  mediaIds: string[],
  executor: Executor = db
): Promise<void> {
  if (mediaIds.length === 0) return;
  await executor
    .insert(enquiryAttachment)
    .values(mediaIds.map((mediaId) => ({ enquiryId, mediaId })));
}

async function publishedName(
  table: typeof treatment | typeof hospital | typeof doctor,
  id: string | null,
  executor: Executor
): Promise<string | null> {
  if (!id) return null;
  const [row] = await executor
    .select({ name: table.name })
    .from(table)
    .where(and(eq(table.id, id), eq(table.status, "published")));
  return row?.name ?? null;
}

/** Names of the published pages an enquiry was sent from; `null` for missing or unpublished ones. */
export async function findPublishedContext(
  ids: { treatmentId: string | null; hospitalId: string | null; doctorId: string | null },
  executor: Executor = db
): Promise<{ treatment: string | null; hospital: string | null; doctor: string | null }> {
  const [treatmentName, hospitalName, doctorName] = await Promise.all([
    publishedName(treatment, ids.treatmentId, executor),
    publishedName(hospital, ids.hospitalId, executor),
    publishedName(doctor, ids.doctorId, executor)
  ]);

  return { treatment: treatmentName, hospital: hospitalName, doctor: doctorName };
}
