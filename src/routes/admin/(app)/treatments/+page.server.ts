import { actorFrom } from "#lib/server/http/actor.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { parseListQuery } from "#lib/server/modules/shared/listing.ts";
import { getTreatments } from "#lib/server/modules/treatment/service.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { catalogue: ["update"] });
  const query = parseListQuery(event.url);

  return { query, treatments: await getTreatments(query) };
};
