import { error } from "@sveltejs/kit";
import { db, type Transaction } from "#lib/server/db/index.ts";
import { ValidationError } from "#lib/server/errors.ts";
import { changesBetween, recordAudit, redactAudit } from "../audit/service.ts";
import { findHospitalById } from "../hospital/repository.ts";
import { assertPublicImages } from "../media/service.ts";
import { authorize, type Actor } from "../shared/actor.ts";
import type { ListQuery } from "../shared/listing.ts";
import { assertPublishedParent, type PublishStatus } from "../shared/publishing.ts";
import { rethrowIfMissingReference } from "../shared/selection.ts";
import { findTreatmentById } from "../treatment/repository.ts";
import {
  deleteTestimonialById,
  findTestimonialById,
  findTestimonialForUpdate,
  insertTestimonial,
  listTestimonials,
  updateTestimonialById,
  type Testimonial
} from "./repository.ts";
import type { TestimonialInput } from "./schemas.ts";

const ENTITY = "testimonial";

export type { Testimonial };

/**
 * A patient's story goes live only with their consent, and the treatment and hospital
 * it links to must be live too. If one of those is unpublished later, the story is
 * shown without that link.
 */
async function assertPublishable(
  story: Pick<Testimonial, "hasConsent" | "treatmentId" | "hospitalId">,
  tx: Transaction
): Promise<void> {
  if (!story.hasConsent) {
    throw new ValidationError(
      "A published story needs the patient's written consent.",
      "hasConsent"
    );
  }

  if (story.treatmentId) {
    const found = await findTreatmentById(story.treatmentId, tx);
    if (!found) throw new ValidationError("Choose a treatment.", "treatmentId");
    assertPublishedParent(found, "treatment", "treatmentId");
  }

  if (story.hospitalId) {
    const found = await findHospitalById(story.hospitalId, tx);
    if (!found) throw new ValidationError("Choose a hospital.", "hospitalId");
    assertPublishedParent(found, "hospital", "hospitalId");
  }
}

export function getTestimonials(query: ListQuery) {
  return listTestimonials(query);
}

export async function getTestimonial(id: string): Promise<Testimonial> {
  const found = await findTestimonialById(id);
  if (!found) error(404, "Testimonial not found.");

  return found;
}

export async function createTestimonial(
  actor: Actor,
  input: TestimonialInput
): Promise<Testimonial> {
  authorize(actor, { content: ["create"] });

  try {
    return await db.transaction(async (tx) => {
      await assertPublicImages({ photoId: input.photoId }, tx);

      const created = await insertTestimonial(input, tx);
      await recordAudit(tx, actor, {
        action: `${ENTITY}.create`,
        entityType: ENTITY,
        entityId: created.id,
        changes: changesBetween({}, created)
      });

      return created;
    });
  } catch (err) {
    rethrowIfMissingReference(err);
    throw err;
  }
}

export async function updateTestimonial(
  actor: Actor,
  id: string,
  input: TestimonialInput
): Promise<Testimonial> {
  authorize(actor, { content: ["update"] });

  try {
    return await db.transaction(async (tx) => {
      const before = await findTestimonialForUpdate(id, tx);
      if (!before) error(404, "Testimonial not found.");
      await assertPublicImages({ photoId: input.photoId }, tx);
      if (before.status === "published") await assertPublishable(input, tx);

      const after = await updateTestimonialById(id, input, tx);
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
    rethrowIfMissingReference(err);
    throw err;
  }
}

export async function setTestimonialStatus(
  actor: Actor,
  id: string,
  status: PublishStatus
): Promise<Testimonial> {
  authorize(actor, { content: ["publish"] });

  return db.transaction(async (tx) => {
    const before = await findTestimonialForUpdate(id, tx);
    if (!before) error(404, "Testimonial not found.");
    if (before.status === status) return before;

    if (status === "published") await assertPublishable(before, tx);

    const after = await updateTestimonialById(id, { status }, tx);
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
 * Deletes a story, even a published one, so a patient who withdraws consent can be
 * taken down at once. The audit log keeps who did it, but not the patient's details.
 * Their photo stays in the media library until someone deletes it there.
 */
export async function deleteTestimonial(actor: Actor, id: string): Promise<void> {
  authorize(actor, { content: ["delete"] });

  await db.transaction(async (tx) => {
    const before = await findTestimonialForUpdate(id, tx);
    if (!before) return;

    await deleteTestimonialById(id, tx);
    await redactAudit(tx, ENTITY, id);
    await recordAudit(tx, actor, { action: `${ENTITY}.delete`, entityType: ENTITY, entityId: id });
  });
}
