import { error } from "@sveltejs/kit";
import { db, type Transaction } from "#lib/server/db/index.ts";
import { ValidationError } from "#lib/server/errors.ts";
import { withContentHtml } from "#lib/server/rich-text.ts";
import { publicPath } from "#lib/public-paths.ts";
import { changesBetween, recordAudit } from "../audit/service.ts";
import { findCityStatusForShare } from "../city/repository.ts";
import { assertPublicImages } from "../media/service.ts";
import { redirectMovedPage } from "../redirect/service.ts";
import { authorize, type Actor } from "../shared/actor.ts";
import type { ListQuery } from "../shared/listing.ts";
import { assertPublishedParent, statusValues, type PublishStatus } from "../shared/publishing.ts";
import { rethrowIfMissingReference, sortedIds } from "../shared/selection.ts";
import { rethrowSlugTaken, slugFor } from "../shared/slug.ts";
import {
  countPublishedDoctorsBasedAt,
  deleteHospitalById,
  findHospitalById,
  findHospitalForUpdate,
  findHospitalLinks,
  insertHospital,
  listHospitalOptions,
  listHospitals,
  replaceHospitalLinks,
  updateHospitalById,
  type Hospital,
  type HospitalLinks
} from "./repository.ts";
import type { HospitalInput } from "./schemas.ts";

const ENTITY = "hospital";
const SLUG_CONSTRAINT = "hospital_slug_unique";

export type { Hospital, HospitalLinks };

/** Locks the chosen city so it can't be unpublished or deleted during this transaction. */
async function lockCity(id: string, tx: Transaction) {
  const found = await findCityStatusForShare(id, tx);
  if (!found) throw new ValidationError("Choose a city.", "cityId");

  return found;
}

/** Splits form input into the hospital's own columns and its links. */
function splitInput({ specialityIds, treatmentIds, galleryImageIds, ...values }: HospitalInput) {
  return { values, links: { specialityIds, treatmentIds, galleryImageIds } };
}

/** A hospital with its links, in the shape the audit log compares. */
function auditView(row: Hospital, links: HospitalLinks) {
  return {
    ...row,
    specialityIds: sortedIds(links.specialityIds),
    treatmentIds: sortedIds(links.treatmentIds),
    galleryImageIds: links.galleryImageIds
  };
}

export function getHospitals(query: ListQuery) {
  return listHospitals(query);
}

export function getHospitalOptions() {
  return listHospitalOptions();
}

/** A hospital and its links, for the edit form. */
export async function getHospital(id: string): Promise<Hospital & HospitalLinks> {
  const found = await findHospitalById(id);
  if (!found) error(404, "Hospital not found.");

  return { ...found, ...(await findHospitalLinks(id)) };
}

export async function createHospital(actor: Actor, input: HospitalInput): Promise<Hospital> {
  authorize(actor, { catalogue: ["create"] });
  const slug = slugFor(input.name, input.slug);
  const { values, links } = splitInput(input);

  try {
    return await db.transaction(async (tx) => {
      await assertPublicImages(
        {
          logoId: input.logoId,
          coverImageId: input.coverImageId,
          galleryImageIds: input.galleryImageIds
        },
        tx
      );
      await lockCity(input.cityId, tx);

      const created = await insertHospital(withContentHtml({ ...values, slug }), tx);
      await replaceHospitalLinks(created.id, links, tx);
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

export async function updateHospital(
  actor: Actor,
  id: string,
  input: HospitalInput
): Promise<Hospital> {
  authorize(actor, { catalogue: ["update"] });
  const slug = slugFor(input.name, input.slug);
  const { values, links } = splitInput(input);

  try {
    return await db.transaction(async (tx) => {
      const before = await findHospitalForUpdate(id, tx);
      if (!before) error(404, "Hospital not found.");
      await assertPublicImages(
        {
          logoId: input.logoId,
          coverImageId: input.coverImageId,
          galleryImageIds: input.galleryImageIds
        },
        tx
      );

      const parent = await lockCity(input.cityId, tx);
      if (before.status === "published") {
        assertPublishedParent(parent, "city", "cityId");
      }

      const linksBefore = await findHospitalLinks(id, tx);
      const after = await updateHospitalById(id, withContentHtml({ ...values, slug }), tx);
      await replaceHospitalLinks(id, links, tx);

      // A page that was ever public may be indexed or linked: keep its old URL working.
      if (before.publishedAt && before.slug !== after.slug) {
        await redirectMovedPage(
          publicPath.hospital(before.slug),
          publicPath.hospital(after.slug),
          tx
        );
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

export async function setHospitalStatus(
  actor: Actor,
  id: string,
  status: PublishStatus
): Promise<Hospital> {
  authorize(actor, { catalogue: ["publish"] });

  return db.transaction(async (tx) => {
    const before = await findHospitalForUpdate(id, tx);
    if (!before) error(404, "Hospital not found.");
    if (before.status === status) return before;

    if (status === "published") {
      const parent = await lockCity(before.cityId, tx);
      assertPublishedParent(parent, "city", "cityId");
    }

    if (before.status === "published") {
      const doctors = await countPublishedDoctorsBasedAt(id, tx);
      if (doctors > 0) {
        throw new ValidationError(
          `Published doctors have this as their main hospital (${doctors}). Change their main hospital or unpublish them first.`
        );
      }
    }

    const after = await updateHospitalById(id, statusValues(before, status), tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.status_change`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, after)
    });

    return after;
  });
}

/** Also removes the hospital's links, gallery and FAQs. Enquiries keep their record. */
export async function deleteHospital(actor: Actor, id: string): Promise<void> {
  authorize(actor, { catalogue: ["delete"] });

  await db.transaction(async (tx) => {
    const before = await findHospitalForUpdate(id, tx);
    if (!before) return;
    if (before.status === "published") {
      throw new ValidationError("Unpublish this hospital before deleting it.");
    }

    const links = await findHospitalLinks(id, tx);
    await deleteHospitalById(id, tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.delete`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(auditView(before, links), {})
    });
  });
}
