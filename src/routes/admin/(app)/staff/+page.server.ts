import { actorFrom } from "#lib/server/http/actor.ts";
import { parseListQuery } from "#lib/server/modules/shared/listing.ts";
import { getStaff } from "#lib/server/modules/staff/service.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  const query = parseListQuery(event.url);

  return { query, staff: await getStaff(actorFrom(event), query) };
};
