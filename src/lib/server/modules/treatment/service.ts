import { error } from "@sveltejs/kit";
import { db, type Transaction } from "#lib/server/db/index.ts";
import { ValidationError } from "#lib/server/errors.ts";
import { withContentHtml } from "#lib/server/rich-text.ts";
import { publicPath } from "#lib/public-paths.ts";
import { changesBetween, recordAudit } from "../audit/service.ts";
import { assertPublicImages } from "../media/service.ts";
import { redirectMovedPage } from "../redirect/service.ts";
import { authorize, type Actor } from "../shared/actor.ts";
import type { ListQuery } from "../shared/listing.ts";
import { assertPublishedParent, statusValues, type PublishStatus } from "../shared/publishing.ts";
import { rethrowSlugTaken, slugFor } from "../shared/slug.ts";
import { findSpecialityStatusForShare } from "../speciality/repository.ts";
import {
  deleteTreatmentById,
  findTreatmentById,
  findTreatmentForUpdate,
  insertTreatment,
  listTreatmentOptions,
  listTreatments,
  updateTreatmentById,
  type Treatment
} from "./repository.ts";
import type { TreatmentInput } from "./schemas.ts";

const ENTITY = "treatment";
const SLUG_CONSTRAINT = "treatment_slug_unique";

export type { Treatment };

/** Locks the chosen speciality so it can't be unpublished or deleted during this transaction. */
async function lockSpeciality(id: string, tx: Transaction) {
  const found = await findSpecialityStatusForShare(id, tx);
  if (!found) throw new ValidationError("Choose a speciality.", "specialityId");

  return found;
}

export function getTreatments(query: ListQuery) {
  return listTreatments(query);
}

export function getTreatmentOptions() {
  return listTreatmentOptions();
}

export async function getTreatment(id: string): Promise<Treatment> {
  const found = await findTreatmentById(id);
  if (!found) error(404, "Treatment not found.");

  return found;
}

export async function createTreatment(actor: Actor, input: TreatmentInput): Promise<Treatment> {
  authorize(actor, { catalogue: ["create"] });
  const slug = slugFor(input.name, input.slug);

  try {
    return await db.transaction(async (tx) => {
      await assertPublicImages({ imageId: input.imageId }, tx);
      await lockSpeciality(input.specialityId, tx);

      const created = await insertTreatment(withContentHtml({ ...input, slug }), tx);
      await recordAudit(tx, actor, {
        action: `${ENTITY}.create`,
        entityType: ENTITY,
        entityId: created.id,
        changes: changesBetween({}, created)
      });

      return created;
    });
  } catch (err) {
    rethrowSlugTaken(err, SLUG_CONSTRAINT);
  }
}

export async function updateTreatment(
  actor: Actor,
  id: string,
  input: TreatmentInput
): Promise<Treatment> {
  authorize(actor, { catalogue: ["update"] });
  const slug = slugFor(input.name, input.slug);

  try {
    return await db.transaction(async (tx) => {
      const before = await findTreatmentForUpdate(id, tx);
      if (!before) error(404, "Treatment not found.");
      await assertPublicImages({ imageId: input.imageId }, tx);

      const parent = await lockSpeciality(input.specialityId, tx);
      if (before.status === "published") {
        assertPublishedParent(parent, "speciality", "specialityId");
      }

      const after = await updateTreatmentById(id, withContentHtml({ ...input, slug }), tx);

      // A page that was ever public may be indexed or linked: keep its old URL working.
      if (before.publishedAt && before.slug !== after.slug) {
        await redirectMovedPage(
          publicPath.treatment(before.slug),
          publicPath.treatment(after.slug),
          tx
        );
      }

      const changes = changesBetween(before, after);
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
    rethrowSlugTaken(err, SLUG_CONSTRAINT);
  }
}

export async function setTreatmentStatus(
  actor: Actor,
  id: string,
  status: PublishStatus
): Promise<Treatment> {
  authorize(actor, { catalogue: ["publish"] });

  return db.transaction(async (tx) => {
    const before = await findTreatmentForUpdate(id, tx);
    if (!before) error(404, "Treatment not found.");
    if (before.status === status) return before;

    if (status === "published") {
      const parent = await lockSpeciality(before.specialityId, tx);
      assertPublishedParent(parent, "speciality", "specialityId");
    }

    const after = await updateTreatmentById(id, statusValues(before, status), tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.status_change`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, after)
    });

    return after;
  });
}

/** Also removes the treatment's FAQs and hospital links. Enquiries keep their record. */
export async function deleteTreatment(actor: Actor, id: string): Promise<void> {
  authorize(actor, { catalogue: ["delete"] });

  await db.transaction(async (tx) => {
    const before = await findTreatmentForUpdate(id, tx);
    if (!before) return;
    if (before.status === "published") {
      throw new ValidationError("Unpublish this treatment before deleting it.");
    }

    await deleteTreatmentById(id, tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.delete`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, {})
    });
  });
}
