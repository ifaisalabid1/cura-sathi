import { actorFrom } from "#lib/server/http/actor.ts";
import { getRedirects } from "#lib/server/modules/redirect/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { parseListQuery } from "#lib/server/modules/shared/listing.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { redirect: ["manage"] });
  const query = parseListQuery(event.url);

  return { query, redirects: await getRedirects(query) };
};
