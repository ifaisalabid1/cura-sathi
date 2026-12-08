import { error } from "@sveltejs/kit";
import { APIError } from "better-auth/api";
import { ADMIN_PASSWORD_RESET } from "#lib/admin-paths.ts";
import { auth } from "#lib/server/auth.ts";
import { db } from "#lib/server/db/index.ts";
import { ValidationError } from "#lib/server/errors.ts";
import { changesBetween, recordAudit } from "../audit/service.ts";
import { authorize, type Actor } from "../shared/actor.ts";
import type { ListQuery } from "../shared/listing.ts";
import {
  deleteSessionsOf,
  deleteTwoFactorOf,
  findStaffAccount,
  findStaffForUpdate,
  listStaff,
  updateStaffById,
  type StaffAccount,
  type StaffUser
} from "./repository.ts";
import type { InviteStaffInput, StaffInput } from "./schemas.ts";

const ENTITY = "user";

export type { StaffAccount };

/*
 * Only admins manage staff, and nobody can change their own role or access. So there is
 * always at least one admin left who can: the admin team can't lock itself out.
 */

export function getStaff(actor: Actor, { q, page }: ListQuery) {
  authorize(actor, { user: ["list"] });
  return listStaff({ q, page });
}

export async function getStaffAccount(actor: Actor, id: string): Promise<StaffAccount> {
  authorize(actor, { user: ["get"] });

  const found = await findStaffAccount(id);
  if (!found) error(404, "Staff member not found.");

  return found;
}

function assertNotSelf(actor: Actor, id: string, message: string): void {
  if (actor.id === id) throw new ValidationError(message);
}

/**
 * Emails a link to choose a password. It's better-auth's "forgot password" link:
 * `sendResetPassword` sees there's no password yet and sends an invitation instead.
 */
async function sendInvitation(email: string): Promise<void> {
  await auth.api.requestPasswordReset({
    body: { email, redirectTo: `${ADMIN_PASSWORD_RESET}/new` }
  });
}

/** Adds a staff account without a password and emails them a link to choose one. */
export async function inviteStaff(
  actor: Actor,
  input: InviteStaffInput
): Promise<{ id: string; email: string }> {
  authorize(actor, { user: ["create", "set-role"] });

  let created: { id: string; email: string };
  try {
    // Called without request headers, better-auth trusts the server: `authorize` above
    // is the permission check.
    ({ user: created } = await auth.api.createUser({ body: input }));
  } catch (err) {
    if (
      err instanceof APIError &&
      err.body?.code === auth.$ERROR_CODES.USER_ALREADY_EXISTS_USE_ANOTHER_EMAIL.code
    ) {
      throw new ValidationError("Someone already has this email address.", "email");
    }
    throw err;
  }

  await recordAudit(db, actor, {
    action: `${ENTITY}.invite`,
    entityType: ENTITY,
    entityId: created.id,
    changes: changesBetween({}, input)
  });
  await sendInvitation(created.email);

  return created;
}

/** A new link for someone who hasn't chosen a password yet, e.g. after the first expired. */
export async function resendInvitation(actor: Actor, id: string): Promise<void> {
  authorize(actor, { user: ["create"] });

  const found = await findStaffAccount(id);
  if (!found) error(404, "Staff member not found.");
  if (found.hasPassword) {
    throw new ValidationError(
      `They've already chosen a password. If they forgot it, they can use "Forgot your password?" on the sign-in page.`
    );
  }
  if (found.banned) throw new ValidationError("Reactivate the account first.");

  await sendInvitation(found.email);
  await recordAudit(db, actor, {
    action: `${ENTITY}.invite_resend`,
    entityType: ENTITY,
    entityId: id,
    // Nothing changed. Without `{}` the log would read it as details removed for privacy.
    changes: {}
  });
}

/** Their name and role. A new role applies from the next page they open. */
export async function updateStaff(actor: Actor, id: string, input: StaffInput): Promise<StaffUser> {
  authorize(actor, { user: ["update"] });

  return db.transaction(async (tx) => {
    const before = await findStaffForUpdate(id, tx);
    if (!before) error(404, "Staff member not found.");

    if (input.role !== before.role) {
      authorize(actor, { user: ["set-role"] });
      if (actor.id === id) {
        throw new ValidationError("You can't change your own role. Ask another admin.", "role");
      }
    }

    const after = await updateStaffById(id, input, tx);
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
}

/**
 * For someone who lost their phone: they sign in with their password again and set up
 * a new authenticator, as on their first day. Signs them out everywhere meanwhile.
 */
export async function resetTwoFactor(actor: Actor, id: string): Promise<void> {
  authorize(actor, { user: ["update"], session: ["revoke"] });
  assertNotSelf(actor, id, "You can't reset your own two-factor. Ask another admin.");

  await db.transaction(async (tx) => {
    const before = await findStaffForUpdate(id, tx);
    if (!before) error(404, "Staff member not found.");
    if (!before.twoFactorEnabled) {
      throw new ValidationError("They haven't set up two-factor yet, so there's nothing to reset.");
    }

    await deleteTwoFactorOf(id, tx);
    const after = await updateStaffById(id, { twoFactorEnabled: false }, tx);
    await deleteSessionsOf(id, tx);

    await recordAudit(tx, actor, {
      action: `${ENTITY}.two_factor_reset`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, after)
    });
  });
}

/**
 * Stops someone signing in, e.g. when they leave, and signs them out everywhere. The
 * account stays, so their name remains on the cases, posts and log entries they touched.
 */
export async function deactivateStaff(actor: Actor, id: string): Promise<void> {
  authorize(actor, { user: ["ban"], session: ["revoke"] });
  assertNotSelf(actor, id, "You can't deactivate your own account. Ask another admin.");

  await db.transaction(async (tx) => {
    const before = await findStaffForUpdate(id, tx);
    if (!before) error(404, "Staff member not found.");
    if (before.banned) return;

    const after = await updateStaffById(
      id,
      { banned: true, banReason: "Deactivated by an admin", banExpires: null },
      tx
    );
    await deleteSessionsOf(id, tx);

    await recordAudit(tx, actor, {
      action: `${ENTITY}.deactivate`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, after)
    });
  });
}

export async function reactivateStaff(actor: Actor, id: string): Promise<void> {
  authorize(actor, { user: ["ban"] });

  await db.transaction(async (tx) => {
    const before = await findStaffForUpdate(id, tx);
    if (!before) error(404, "Staff member not found.");
    if (!before.banned) return;

    const after = await updateStaffById(
      id,
      { banned: false, banReason: null, banExpires: null },
      tx
    );

    await recordAudit(tx, actor, {
      action: `${ENTITY}.reactivate`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, after)
    });
  });
}
