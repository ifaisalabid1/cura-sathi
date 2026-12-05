import { ORIGIN } from "$app/env/private";
import { getSitemapIndex } from "#lib/server/modules/sitemap/service.ts";
import { sitemapIndexXml, xmlResponse } from "#lib/server/modules/sitemap/xml.ts";
import type { RequestHandler } from "./$types";

/** Lists every sitemap file; `robots.txt` points crawlers here. */
export const GET: RequestHandler = async () => {
  const files = await getSitemapIndex();

  return xmlResponse(
    sitemapIndexXml(files.map(({ path, lastModified }) => ({ loc: ORIGIN + path, lastModified })))
  );
};
