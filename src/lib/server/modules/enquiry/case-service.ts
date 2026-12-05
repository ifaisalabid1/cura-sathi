import { error } from "@sveltejs/kit";
import { db } from "#lib/server/db/index.ts";
import { isMissingReference } from "#lib/server/db/errors.ts";
import { ValidationError } from "#lib/server/errors.ts";
import { can, STAFF_ROLES } from "#lib/server/permissions.ts";
import { canMoveTo, STATUS_LABELS } from "#lib/enquiry-workflow.ts";
import { changesBetween, recordAudit } from "../audit/service.ts";
import { documentDownloadUrl } from "../media/service.ts";
import { authorize, type Actor } from "../shared/actor.ts";
import {
  deleteEnquiryById,
  findAttachedReport,
  findEnquiryDetail,
  findEnquiryForUpdate,
  findEnquiryHistory,
  findStaffMember,
  insertNote,
  listActiveStaff,
  listEnquiries,
  updateEnquiryById,
  type Enquiry,
  type EnquiryDetail
} from "./repository.ts";
import type { EnquiryListQuery, StatusChangeInput } from "./schemas.ts";

const ENTITY = "enquiry";

/** Roles that can be given cases: those allowed to work on them. */
const CASE_HANDLER_ROLES = STAFF_ROLES.filter((role) => can(role, { enquiry: ["update"] }));

export type { EnquiryDetail };

export function getEnquiries(actor: Actor, query: EnquiryListQuery) {
  authorize(actor, { enquiry: ["read"] });
  return listEnquiries(query, actor.id);
}

export async function getEnquiry(actor: Actor, id: string): Promise<EnquiryDetail> {
  authorize(actor, { enquiry: ["read"] });

  const found = await findEnquiryDetail(id);
  if (!found) error(404, "Enquiry not found.");

  return found;
}

export function getEnquiryHistory(actor: Actor, id: string) {
  authorize(actor, { enquiry: ["read"] });
  return findEnquiryHistory(id);
}

/** Staff a case can be assigned to. */
export function getCaseHandlers(actor: Actor) {
  authorize(actor, { enquiry: ["read"] });
  return listActiveStaff(CASE_HANDLER_ROLES);
}

export async function setEnquiryStatus(
  actor: Actor,
  id: string,
  { status, lostReason }: StatusChangeInput
): Promise<Enquiry> {
  authorize(actor, { enquiry: ["update"] });

  return db.transaction(async (tx) => {
    const before = await findEnquiryForUpdate(id, tx);
    if (!before) error(404, "Enquiry not found.");
    if (before.status === status) return before;

    if (!canMoveTo(before.status, status)) {
      throw new ValidationError(
        `A case can't move from "${STATUS_LABELS[before.status]}" to "${STATUS_LABELS[status]}".`,
        "status"
      );
    }

    const after = await updateEnquiryById(
      id,
      { status, lostReason: status === "lost" ? lostReason : null },
      tx
    );
    await recordAudit(tx, actor, {
      action: `${ENTITY}.status_change`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, after)
    });

    return after;
  });
}

/**
 * Gives the case to a case handler, or unassigns it (`null`). Assigning needs the
 * `assign` permission, except that anyone working on cases may take an unassigned one.
 */
export async function assignEnquiry(
  actor: Actor,
  id: string,
  assigneeId: string | null
): Promise<Enquiry> {
  authorize(actor, { enquiry: ["update"] });

  return db.transaction(async (tx) => {
    const before = await findEnquiryForUpdate(id, tx);
    if (!before) error(404, "Enquiry not found.");
    if (before.assignedToId === assigneeId) return before;

    const takingUnassigned = assigneeId === actor.id && before.assignedToId === null;
    if (!takingUnassigned) authorize(actor, { enquiry: ["assign"] });

    if (assigneeId) {
      const member = await findStaffMember(assigneeId, tx);
      if (!member || member.banned || !can(member.role, { enquiry: ["update"] })) {
        throw new ValidationError("Choose an active case manager.", "assigneeId");
      }
    }

    const after = await updateEnquiryById(id, { assignedToId: assigneeId }, tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.assign`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, after)
    });

    return after;
  });
}

/** Adds an internal note. Notes are never edited or deleted, so the case keeps its record. */
export async function addEnquiryNote(actor: Actor, id: string, body: string): Promise<void> {
  authorize(actor, { enquiry: ["update"] });

  try {
    await insertNote({ enquiryId: id, authorId: actor.id, body });
  } catch (err) {
    if (isMissingReference(err)) error(404, "Enquiry not found.");
    throw err;
  }
}

/**
 * A 5-minute download link for one of the patient's reports. Every download is
 * recorded, since these are medical records.
 */
export async function reportDownloadUrl(
  actor: Actor,
  enquiryId: string,
  mediaId: string
): Promise<string> {
  authorize(actor, { enquiry: ["read"] });

  const report = await findAttachedReport(enquiryId, mediaId);
  if (!report) error(404, "Report not found.");

  await recordAudit(db, actor, {
    action: `${ENTITY}.report_download`,
    entityType: ENTITY,
    entityId: enquiryId,
    changes: { report: { from: null, to: report.id } }
  });

  return documentDownloadUrl(report);
}

/**
 * Permanently deletes an enquiry, e.g. when a patient asks for their data to be erased.
 * Notes and attachment links go with it; the report files are then unattached and are
 * removed by the nightly purge. The audit entry keeps only the case number.
 */
export async function deleteEnquiry(actor: Actor, id: string): Promise<void> {
  authorize(actor, { enquiry: ["delete"] });

  await db.transaction(async (tx) => {
    const before = await findEnquiryForUpdate(id, tx);
    if (!before) return;

    await deleteEnquiryById(id, tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.delete`,
      entityType: ENTITY,
      entityId: id,
      changes: { number: { from: before.number, to: null } }
    });
  });
}
