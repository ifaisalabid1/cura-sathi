import { actorFrom } from "#lib/server/http/actor.ts";
import { getFaqs } from "#lib/server/modules/faq/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { parseListQuery } from "#lib/server/modules/shared/listing.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { content: ["update"] });
  const query = parseListQuery(event.url);

  return { query, faqs: await getFaqs(query) };
};
