import { error } from "@sveltejs/kit";
import { ORIGIN } from "$app/env/private";
import { getSitemap, isSitemapName } from "#lib/server/modules/sitemap/service.ts";
import { urlSetXml, xmlResponse } from "#lib/server/modules/sitemap/xml.ts";
import type { RequestHandler } from "./$types";

/** One sitemap file, e.g. `/sitemaps/hospitals/1.xml`. */
export const GET: RequestHandler = async ({ params }) => {
  const { name } = params;
  if (!isSitemapName(name) || !/^[1-9]\d{0,3}$/.test(params.page)) error(404, "Not found.");

  const pages = await getSitemap(name, Number(params.page));
  if (!pages) error(404, "Not found.");

  return xmlResponse(
    urlSetXml(pages.map(({ path, lastModified }) => ({ loc: ORIGIN + path, lastModified })))
  );
};
