import { actorFrom } from "#lib/server/http/actor.ts";
import { getEnquiry } from "#lib/server/modules/enquiry/case-service.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  const enquiry = await getEnquiry(actorFrom(event), event.params.id);
  return { enquiry };
};
