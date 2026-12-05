import { error } from "@sveltejs/kit";
import { can, type Permissions } from "#lib/server/permissions.ts";

/** The staff member performing an action. Recorded in the audit log. */
export type Actor = {
  id: string;
  role: string | null | undefined;
  ipAddress: string | null;
};

/** Stops the action with a 403 unless the actor's role allows every listed permission. */
export function authorize(actor: Actor, permissions: Permissions): void {
  if (!can(actor.role, permissions)) error(403, "You do not have permission to do this.");
}
