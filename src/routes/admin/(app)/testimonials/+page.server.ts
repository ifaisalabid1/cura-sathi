import { actorFrom } from "#lib/server/http/actor.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { parseListQuery } from "#lib/server/modules/shared/listing.ts";
import { getTestimonials } from "#lib/server/modules/testimonial/service.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { content: ["update"] });
  const query = parseListQuery(event.url);

  return { query, testimonials: await getTestimonials(query) };
};
