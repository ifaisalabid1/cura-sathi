import { actorFrom } from "#lib/server/http/actor.ts";
import { getAuditLog, parseAuditQuery } from "#lib/server/modules/audit/service.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  const query = parseAuditQuery(event.url);

  return { query, entries: await getAuditLog(actorFrom(event), query) };
};
