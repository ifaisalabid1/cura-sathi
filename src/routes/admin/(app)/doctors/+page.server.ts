import { actorFrom } from "#lib/server/http/actor.ts";
import { getDoctors } from "#lib/server/modules/doctor/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { parseListQuery } from "#lib/server/modules/shared/listing.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { catalogue: ["update"] });
  const query = parseListQuery(event.url);

  return { query, doctors: await getDoctors(query) };
};
