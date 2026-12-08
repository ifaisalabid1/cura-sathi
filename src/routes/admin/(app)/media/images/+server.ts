import { error, json } from "@sveltejs/kit";
import { z } from "zod";
import { actorFrom } from "#lib/server/http/actor.ts";
import { getLibraryImages, getLibraryPage } from "#lib/server/modules/media/service.ts";
import { parseListQuery } from "#lib/server/modules/shared/listing.ts";
import type { RequestHandler } from "./$types";

/** A gallery holds at most 30, so 50 is plenty. */
const idsInput = z.array(z.uuid()).min(1).max(50);

/**
 * The image picker's data. `?ids=a,b` returns those images, to show what fields have
 * chosen. Otherwise `?q=…&page=…` returns a page of the library.
 */
export const GET: RequestHandler = async (event) => {
  const actor = actorFrom(event);

  const ids = event.url.searchParams.get("ids");
  if (ids !== null) {
    const parsed = idsInput.safeParse(ids.split(","));
    if (!parsed.success) error(400, "Ask for 1 to 50 image ids.");
    return json(await getLibraryImages(actor, parsed.data));
  }

  return json(await getLibraryPage(actor, parseListQuery(event.url)));
};
