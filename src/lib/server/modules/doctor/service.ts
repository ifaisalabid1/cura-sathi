import { error } from "@sveltejs/kit";
import { db, type Transaction } from "#lib/server/db/index.ts";
import { ValidationError } from "#lib/server/errors.ts";
import { withContentHtml } from "#lib/server/rich-text.ts";
import { publicPath } from "#lib/public-paths.ts";
import { changesBetween, recordAudit } from "../audit/service.ts";
import { findHospitalStatusForShare } from "../hospital/repository.ts";
import { assertPublicImages } from "../media/service.ts";
import { redirectMovedPage } from "../redirect/service.ts";
import { authorize, type Actor } from "../shared/actor.ts";
import type { ListQuery } from "../shared/listing.ts";
import { assertPublishedParent, statusValues, type PublishStatus } from "../shared/publishing.ts";
import { rethrowIfMissingReference, sortedIds } from "../shared/selection.ts";
import { rethrowSlugTaken, slugFor } from "../shared/slug.ts";
import {
  deleteDoctorById,
  findDoctorById,
  findDoctorForUpdate,
  findDoctorLinks,
  insertDoctor,
  listDoctorOptions,
  listDoctors,
  replaceDoctorLinks,
  updateDoctorById,
  type Doctor,
  type DoctorLinks
} from "./repository.ts";
import type { DoctorInput } from "./schemas.ts";

const ENTITY = "doctor";
const SLUG_CONSTRAINT = "doctor_slug_unique";

export type { Doctor, DoctorLinks };

/**
 * A live profile needs a published main hospital: it is shown with the name and
 * is where enquiries for this doctor go. The hospital is locked until the transaction ends.
 */
async function assertPublishedMainHospital(primaryHospitalId: string | null, tx: Transaction) {
  if (!primaryHospitalId) {
    throw new ValidationError("Add the doctor's main hospital first.", "primaryHospitalId");
  }

  const main = await findHospitalStatusForShare(primaryHospitalId, tx);
  if (!main) {
    throw new ValidationError("Choose the main hospital again.", "primaryHospitalId");
  }
  assertPublishedParent(main, "hospital", "primaryHospitalId");
}

function splitInput({ specialityIds, hospitalIds, primaryHospitalId, ...values }: DoctorInput) {
  return { values, links: { specialityIds, hospitalIds, primaryHospitalId } };
}

/** A doctor with its links, in the shape the audit log compares. */
function auditView(row: Doctor, links: DoctorLinks) {
  return {
    ...row,
    specialityIds: sortedIds(links.specialityIds),
    hospitalIds: sortedIds(links.hospitalIds),
    primaryHospitalId: links.primaryHospitalId
  };
}

export function getDoctors(query: ListQuery) {
  return listDoctors(query);
}

export function getDoctorOptions() {
  return listDoctorOptions();
}

/** A doctor and their links, for the edit form. */
export async function getDoctor(id: string): Promise<Doctor & DoctorLinks> {
  const found = await findDoctorById(id);
  if (!found) error(404, "Doctor not found.");

  return { ...found, ...(await findDoctorLinks(id)) };
}

export async function createDoctor(actor: Actor, input: DoctorInput): Promise<Doctor> {
  authorize(actor, { catalogue: ["create"] });
  const slug = slugFor(input.name, input.slug);
  const { values, links } = splitInput(input);

  try {
    return await db.transaction(async (tx) => {
      await assertPublicImages({ photoId: input.photoId }, tx);

      const created = await insertDoctor(withContentHtml({ ...values, slug }), tx);
      await replaceDoctorLinks(created.id, links, tx);
      await recordAudit(tx, actor, {
        action: `${ENTITY}.create`,
        entityType: ENTITY,
        entityId: created.id,
        changes: changesBetween({}, auditView(created, links))
      });

      return created;
    });
  } catch (err) {
    rethrowIfMissingReference(err);
    rethrowSlugTaken(err, SLUG_CONSTRAINT);
  }
}

export async function updateDoctor(actor: Actor, id: string, input: DoctorInput): Promise<Doctor> {
  authorize(actor, { catalogue: ["update"] });
  const slug = slugFor(input.name, input.slug);
  const { values, links } = splitInput(input);

  try {
    return await db.transaction(async (tx) => {
      const before = await findDoctorForUpdate(id, tx);
      if (!before) error(404, "Doctor not found.");
      await assertPublicImages({ photoId: input.photoId }, tx);
      if (before.status === "published") {
        await assertPublishedMainHospital(links.primaryHospitalId, tx);
      }

      const linksBefore = await findDoctorLinks(id, tx);
      const after = await updateDoctorById(id, withContentHtml({ ...values, slug }), tx);
      await replaceDoctorLinks(id, links, tx);

      // A page that was ever public may be indexed or linked: keep its old URL working.
      if (before.publishedAt && before.slug !== after.slug) {
        await redirectMovedPage(publicPath.doctor(before.slug), publicPath.doctor(after.slug), tx);
      }

      const changes = changesBetween(auditView(before, linksBefore), auditView(after, links));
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
  } catch (err) {
    rethrowIfMissingReference(err);
    rethrowSlugTaken(err, SLUG_CONSTRAINT);
  }
}

export async function setDoctorStatus(
  actor: Actor,
  id: string,
  status: PublishStatus
): Promise<Doctor> {
  authorize(actor, { catalogue: ["publish"] });

  return db.transaction(async (tx) => {
    const before = await findDoctorForUpdate(id, tx);
    if (!before) error(404, "Doctor not found.");
    if (before.status === status) return before;

    if (status === "published") {
      const { primaryHospitalId } = await findDoctorLinks(id, tx);
      await assertPublishedMainHospital(primaryHospitalId, tx);
    }

    const after = await updateDoctorById(id, statusValues(before, status), tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.status_change`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, after)
    });

    return after;
  });
}

/** Also removes the doctor's links. Enquiries and blog reviews keep their record. */
export async function deleteDoctor(actor: Actor, id: string): Promise<void> {
  authorize(actor, { catalogue: ["delete"] });

  await db.transaction(async (tx) => {
    const before = await findDoctorForUpdate(id, tx);
    if (!before) return;
    if (before.status === "published") {
      throw new ValidationError("Unpublish this doctor's profile before deleting it.");
    }

    const links = await findDoctorLinks(id, tx);
    await deleteDoctorById(id, tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.delete`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(auditView(before, links), {})
    });
  });
}
