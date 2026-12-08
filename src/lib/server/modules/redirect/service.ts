import { error } from "@sveltejs/kit";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import { isUniqueViolation } from "#lib/server/db/errors.ts";
import { ValidationError } from "#lib/server/errors.ts";
import { changesBetween, recordAudit } from "../audit/service.ts";
import { authorize, type Actor } from "../shared/actor.ts";
import type { ListQuery } from "../shared/listing.ts";
import {
  deleteRedirectById,
  deleteRedirectFrom,
  findRedirectById,
  findRedirectForUpdate,
  findRedirectFrom,
  insertRedirect,
  listRedirects,
  recordRedirectHit,
  retargetRedirects,
  updateRedirectById,
  upsertRedirect,
  type Redirect,
  type RedirectStatus
} from "./repository.ts";
import type { RedirectInput } from "./schemas.ts";

const ENTITY = "redirect";
const FROM_PATH_CONSTRAINT = "redirect_fromPath_unique";

export type { Redirect, RedirectStatus };

/**
 * Keeps an old public URL working after its page moves, so search rankings and
 * shared links carry over. Run it in the transaction that changes the slug.
 */
export async function redirectMovedPage(
  fromPath: string,
  toPath: string,
  executor: Executor
): Promise<void> {
  // The new URL is live: drop any redirect that would send it elsewhere (e.g. a rename back).
  await deleteRedirectFrom(toPath, executor);
  // Older URLs of this page go straight to the new one, never through a chain.
  await retargetRedirects(fromPath, toPath, executor);
  await upsertRedirect(fromPath, toPath, executor);
}

/** The new location of a page that moved from `path`, if it did. */
export function findMovedPage(path: string) {
  return recordRedirectHit(path);
}

export function getRedirects({ q, page }: ListQuery) {
  return listRedirects({ q, page });
}

export async function getRedirect(id: string): Promise<Redirect> {
  const found = await findRedirectById(id);
  if (!found) error(404, "Redirect not found.");

  return found;
}

/**
 * Visitors go through one redirect at most: the new address must not redirect again,
 * and redirects that led to the old address are pointed straight at the new one.
 */
async function avoidChains(input: RedirectInput, id: string | null, tx: Transaction) {
  const onward = await findRedirectFrom(input.toPath, tx);
  if (onward && onward.id !== id) {
    throw new ValidationError(
      `${input.toPath} redirects to ${onward.toPath}. Point straight there instead.`,
      "toPath"
    );
  }

  await retargetRedirects(input.fromPath, input.toPath, tx);
}

function rethrowFromPathTaken(err: unknown): never {
  if (isUniqueViolation(err, FROM_PATH_CONSTRAINT)) {
    throw new ValidationError(
      "This address already redirects. Edit that redirect instead.",
      "fromPath"
    );
  }
  throw err;
}

export async function createRedirect(actor: Actor, input: RedirectInput): Promise<Redirect> {
  authorize(actor, { redirect: ["manage"] });

  try {
    return await db.transaction(async (tx) => {
      await avoidChains(input, null, tx);

      const created = await insertRedirect(input, tx);
      await recordAudit(tx, actor, {
        action: `${ENTITY}.create`,
        entityType: ENTITY,
        entityId: created.id,
        changes: changesBetween({}, created)
      });

      return created;
    });
  } catch (err) {
    rethrowFromPathTaken(err);
  }
}

export async function updateRedirect(
  actor: Actor,
  id: string,
  input: RedirectInput
): Promise<Redirect> {
  authorize(actor, { redirect: ["manage"] });

  try {
    return await db.transaction(async (tx) => {
      const before = await findRedirectForUpdate(id, tx);
      if (!before) error(404, "Redirect not found.");
      await avoidChains(input, id, tx);

      const after = await updateRedirectById(id, input, tx);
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
    rethrowFromPathTaken(err);
  }
}

export async function deleteRedirect(actor: Actor, id: string): Promise<void> {
  authorize(actor, { redirect: ["manage"] });

  await db.transaction(async (tx) => {
    const before = await findRedirectForUpdate(id, tx);
    if (!before) return;

    await deleteRedirectById(id, tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.delete`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, {})
    });
  });
}
