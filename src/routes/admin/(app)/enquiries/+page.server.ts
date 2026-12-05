import { actorFrom } from "#lib/server/http/actor.ts";
import { getCaseHandlers, getEnquiries } from "#lib/server/modules/enquiry/case-service.ts";
import { parseEnquiryListQuery } from "#lib/server/modules/enquiry/schemas.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  const actor = actorFrom(event);
  const query = parseEnquiryListQuery(event.url);

  const [enquiries, handlers] = await Promise.all([
    getEnquiries(actor, query),
    getCaseHandlers(actor)
  ]);

  return { query, enquiries, handlers };
};
