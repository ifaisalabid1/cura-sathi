import { actorFrom } from "#lib/server/http/actor.ts";
import { getBlogPosts } from "#lib/server/modules/blog/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { parseListQuery } from "#lib/server/modules/shared/listing.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { content: ["update"] });
  const query = parseListQuery(event.url);

  return { query, posts: await getBlogPosts(query) };
};
