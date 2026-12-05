import { error } from "@sveltejs/kit";
import { db } from "#lib/server/db/index.ts";
import { changesBetween, recordAudit } from "../audit/service.ts";
import { authorize, type Actor } from "../shared/actor.ts";
import type { ListQuery } from "../shared/listing.ts";
import type { PublishStatus } from "../shared/publishing.ts";
import { rethrowIfMissingReference } from "../shared/selection.ts";
import {
  deleteFaqById,
  findFaqById,
  findFaqForUpdate,
  insertFaq,
  listFaqs,
  listFaqsFor,
  updateFaqById,
  type Faq,
  type FaqParent
} from "./repository.ts";
import type { FaqInput } from "./schemas.ts";

const ENTITY = "faq";

export type { Faq, FaqParent };

export function getFaqs(query: ListQuery) {
  return listFaqs(query);
}

/** The questions on one page, for editing them next to that page. */
export function getFaqsFor(parent: FaqParent) {
  return listFaqsFor(parent);
}

export async function getFaq(id: string): Promise<Faq> {
  const found = await findFaqById(id);
  if (!found) error(404, "Question not found.");

  return found;
}

export async function createFaq(actor: Actor, input: FaqInput): Promise<Faq> {
  authorize(actor, { content: ["create"] });

  try {
    return await db.transaction(async (tx) => {
      const created = await insertFaq(input, tx);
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

export async function updateFaq(actor: Actor, id: string, input: FaqInput): Promise<Faq> {
  authorize(actor, { content: ["update"] });

  try {
    return await db.transaction(async (tx) => {
      const before = await findFaqForUpdate(id, tx);
      if (!before) error(404, "Question not found.");

      const after = await updateFaqById(id, input, tx);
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

/**
 * Questions have no page of their own: a published one shows wherever its page is
 * live, so publishing needs no other checks.
 */
export async function setFaqStatus(actor: Actor, id: string, status: PublishStatus): Promise<Faq> {
  authorize(actor, { content: ["publish"] });

  return db.transaction(async (tx) => {
    const before = await findFaqForUpdate(id, tx);
    if (!before) error(404, "Question not found.");
    if (before.status === status) return before;

    const after = await updateFaqById(id, { status }, tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.status_change`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, after)
    });

    return after;
  });
}

export async function deleteFaq(actor: Actor, id: string): Promise<void> {
  authorize(actor, { content: ["delete"] });

  await db.transaction(async (tx) => {
    const before = await findFaqForUpdate(id, tx);
    if (!before) return;

    await deleteFaqById(id, tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.delete`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, {})
    });
  });
}
