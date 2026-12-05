import { error, type RequestEvent } from "@sveltejs/kit";
import type { Actor } from "#lib/server/modules/shared/actor.ts";

/** The signed-in staff member making this request, for service calls. */
export function actorFrom(event: RequestEvent): Actor {
  const { user } = event.locals;
  if (!user) error(401, "Please sign in.");

  return { id: user.id, role: user.role, ipAddress: event.getClientAddress() || null };
}
