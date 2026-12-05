import { and, asc, desc, eq, ilike, inArray, isNull, like, ne, or, type SQL } from "drizzle-orm";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import {
  auditLog,
  doctor,
  enquiry,
  enquiryAttachment,
  enquiryNote,
  hospital,
  media,
  treatment,
  user
} from "#lib/server/db/schema/index.ts";
import { containsPattern, PAGE_SIZE, type Page } from "../shared/listing.ts";
import type { EnquiryListQuery } from "./schemas.ts";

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

/* --------------------------------- Case management --------------------------------- */

export type EnquiryListItem = Pick<
  Enquiry,
  "id" | "number" | "fullName" | "countryCode" | "status" | "createdAt"
> & { treatment: string | null; assignee: string | null };

/** Matches a name, email, phone digits or case number (`1042`, `BC-1042`). */
function matching(q: string): SQL | undefined {
  const digits = q.replace(/\D/g, "");
  const caseNumber = /^(bc-?)?\d{1,9}$/i.test(q) ? Number(digits) : null;

  return or(
    ilike(enquiry.fullName, containsPattern(q)),
    ilike(enquiry.email, containsPattern(q)),
    digits.length >= 4 ? like(enquiry.phone, `%${digits}%`) : undefined,
    caseNumber === null ? undefined : eq(enquiry.number, caseNumber)
  );
}

/** Newest first. Spam is hidden unless asked for. */
export async function listEnquiries(
  { q, status, assignee, page }: EnquiryListQuery,
  viewerId: string,
  executor: Executor = db
): Promise<Page<EnquiryListItem>> {
  const filters: (SQL | undefined)[] = [
    status ? eq(enquiry.status, status) : ne(enquiry.status, "spam")
  ];
  if (assignee === "me") filters.push(eq(enquiry.assignedToId, viewerId));
  else if (assignee === "unassigned") filters.push(isNull(enquiry.assignedToId));
  else if (assignee) filters.push(eq(enquiry.assignedToId, assignee));
  if (q) filters.push(matching(q));
  const where = and(...filters);

  const [items, total] = await Promise.all([
    executor
      .select({
        id: enquiry.id,
        number: enquiry.number,
        fullName: enquiry.fullName,
        countryCode: enquiry.countryCode,
        status: enquiry.status,
        createdAt: enquiry.createdAt,
        treatment: treatment.name,
        assignee: user.name
      })
      .from(enquiry)
      .leftJoin(treatment, eq(treatment.id, enquiry.treatmentId))
      .leftJoin(user, eq(user.id, enquiry.assignedToId))
      .where(where)
      .orderBy(desc(enquiry.createdAt))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(enquiry, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}

/** An enquiry with everything the case view shows. */
export async function findEnquiryDetail(id: string, executor: Executor = db) {
  return executor.query.enquiry.findFirst({
    where: eq(enquiry.id, id),
    with: {
      treatment: { columns: { id: true, name: true } },
      hospital: { columns: { id: true, name: true } },
      doctor: { columns: { id: true, name: true } },
      assignedTo: { columns: { id: true, name: true } },
      attachments: {
        columns: {},
        with: {
          media: { columns: { id: true, originalName: true, mimeType: true, sizeBytes: true } }
        }
      },
      notes: {
        columns: { id: true, body: true, createdAt: true },
        orderBy: (note) => [desc(note.createdAt)],
        with: { author: { columns: { name: true } } }
      }
    }
  });
}

export type EnquiryDetail = NonNullable<Awaited<ReturnType<typeof findEnquiryDetail>>>;

/** Status changes, assignments and report downloads, newest first. */
export async function findEnquiryHistory(id: string, executor: Executor = db) {
  return executor
    .select({
      action: auditLog.action,
      changes: auditLog.changes,
      createdAt: auditLog.createdAt,
      actor: user.name
    })
    .from(auditLog)
    .leftJoin(user, eq(user.id, auditLog.actorId))
    .where(and(eq(auditLog.entityType, "enquiry"), eq(auditLog.entityId, id)))
    .orderBy(desc(auditLog.createdAt));
}

export async function findEnquiryForUpdate(
  id: string,
  tx: Transaction
): Promise<Enquiry | undefined> {
  const [row] = await tx.select().from(enquiry).where(eq(enquiry.id, id)).for("update");
  return row;
}

/** Updates an enquiry that exists: lock it with `findEnquiryForUpdate` first. */
export async function updateEnquiryById(
  id: string,
  values: Partial<NewEnquiry>,
  executor: Executor = db
): Promise<Enquiry> {
  const [row] = await executor.update(enquiry).set(values).where(eq(enquiry.id, id)).returning();
  return row;
}

export async function deleteEnquiryById(id: string, executor: Executor = db): Promise<void> {
  await executor.delete(enquiry).where(eq(enquiry.id, id));
}

export async function insertNote(
  values: typeof enquiryNote.$inferInsert,
  executor: Executor = db
): Promise<void> {
  await executor.insert(enquiryNote).values(values);
}

/** A report attached to this enquiry (not to another one). */
export async function findAttachedReport(
  enquiryId: string,
  mediaId: string,
  executor: Executor = db
) {
  const [row] = await executor
    .select({ media })
    .from(enquiryAttachment)
    .innerJoin(media, eq(media.id, enquiryAttachment.mediaId))
    .where(and(eq(enquiryAttachment.enquiryId, enquiryId), eq(enquiryAttachment.mediaId, mediaId)));
  return row?.media;
}

export type StaffMember = Pick<typeof user.$inferSelect, "id" | "name" | "role" | "banned">;

export async function findStaffMember(
  id: string,
  executor: Executor = db
): Promise<StaffMember | undefined> {
  const [row] = await executor
    .select({ id: user.id, name: user.name, role: user.role, banned: user.banned })
    .from(user)
    .where(eq(user.id, id));
  return row;
}

/** Active staff with one of the given roles, for the "assign to" select. */
export async function listActiveStaff(
  roles: string[],
  executor: Executor = db
): Promise<{ id: string; name: string }[]> {
  return executor
    .select({ id: user.id, name: user.name })
    .from(user)
    .where(and(inArray(user.role, roles), or(isNull(user.banned), eq(user.banned, false))))
    .orderBy(asc(user.name));
}
