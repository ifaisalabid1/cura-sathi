import { error } from "@sveltejs/kit";
import { db } from "#lib/server/db/index.ts";
import { isStillReferenced } from "#lib/server/db/errors.ts";
import { ValidationError } from "#lib/server/errors.ts";
import { withContentHtml } from "#lib/server/rich-text.ts";
import { publicPath } from "#lib/public-paths.ts";
import { changesBetween, recordAudit } from "../audit/service.ts";
import { assertPublicImages } from "../media/service.ts";
import { redirectMovedPage } from "../redirect/service.ts";
import { authorize, type Actor } from "../shared/actor.ts";
import type { ListQuery } from "../shared/listing.ts";
import { statusValues, type PublishStatus } from "../shared/publishing.ts";
import { rethrowSlugTaken, slugFor } from "../shared/slug.ts";
import {
  countPublishedTreatmentsIn,
  deleteSpecialityById,
  findSpecialityById,
  findSpecialityForUpdate,
  insertSpeciality,
  listSpecialities,
  listSpecialityOptions,
  updateSpecialityById,
  type Speciality
} from "./repository.ts";
import type { SpecialityInput } from "./schemas.ts";

const ENTITY = "speciality";
const SLUG_CONSTRAINT = "speciality_slug_unique";

export type { Speciality };

export function getSpecialities(query: ListQuery) {
  return listSpecialities(query);
}

export function getSpecialityOptions() {
  return listSpecialityOptions();
}

export async function getSpeciality(id: string): Promise<Speciality> {
  const found = await findSpecialityById(id);
  if (!found) error(404, "Speciality not found.");

  return found;
}

export async function createSpeciality(actor: Actor, input: SpecialityInput): Promise<Speciality> {
  authorize(actor, { catalogue: ["create"] });
  const slug = slugFor(input.name, input.slug);

  try {
    return await db.transaction(async (tx) => {
      await assertPublicImages({ imageId: input.imageId }, tx);
      const created = await insertSpeciality(withContentHtml({ ...input, slug }), tx);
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

export async function updateSpeciality(
  actor: Actor,
  id: string,
  input: SpecialityInput
): Promise<Speciality> {
  authorize(actor, { catalogue: ["update"] });
  const slug = slugFor(input.name, input.slug);

  try {
    return await db.transaction(async (tx) => {
      const before = await findSpecialityForUpdate(id, tx);
      if (!before) error(404, "Speciality not found.");
      await assertPublicImages({ imageId: input.imageId }, tx);

      const after = await updateSpecialityById(id, withContentHtml({ ...input, slug }), tx);

      // A page that was ever public may be indexed or linked: keep its old URL working.
      if (before.publishedAt && before.slug !== after.slug) {
        await redirectMovedPage(
          publicPath.speciality(before.slug),
          publicPath.speciality(after.slug),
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

export async function setSpecialityStatus(
  actor: Actor,
  id: string,
  status: PublishStatus
): Promise<Speciality> {
  authorize(actor, { catalogue: ["publish"] });

  return db.transaction(async (tx) => {
    const before = await findSpecialityForUpdate(id, tx);
    if (!before) error(404, "Speciality not found.");
    if (before.status === status) return before;

    if (before.status === "published") {
      const live = await countPublishedTreatmentsIn(id, tx);
      if (live > 0) {
        throw new ValidationError(
          `This speciality has published treatments (${live}). Unpublish or move them first.`
        );
      }
    }

    const after = await updateSpecialityById(id, statusValues(before, status), tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.status_change`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, after)
    });

    return after;
  });
}

export async function deleteSpeciality(actor: Actor, id: string): Promise<void> {
  authorize(actor, { catalogue: ["delete"] });

  try {
    await db.transaction(async (tx) => {
      const before = await findSpecialityForUpdate(id, tx);
      if (!before) return;
      if (before.status === "published") {
        throw new ValidationError("Unpublish this speciality before deleting it.");
      }

      await deleteSpecialityById(id, tx);
      await recordAudit(tx, actor, {
        action: `${ENTITY}.delete`,
        entityType: ENTITY,
        entityId: id,
        changes: changesBetween(before, {})
      });
    });
  } catch (err) {
    if (isStillReferenced(err)) {
      throw new ValidationError(
        "Treatments still belong to this speciality. Move or delete them first."
      );
    }
    throw err;
  }
}
