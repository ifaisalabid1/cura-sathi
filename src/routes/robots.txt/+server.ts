import { ORIGIN } from "$app/env/private";
import type { RequestHandler } from "./$types";

/**
 * Lets crawlers in everywhere. `/admin` isn't listed, so the file doesn't point to
 * it; its pages send `noindex` instead.
 */
export const GET: RequestHandler = () =>
  new Response(`User-agent: *\nAllow: /\n\nSitemap: ${ORIGIN}/sitemap.xml\n`, {
    headers: {
      "content-type": "text/plain; charset=utf-8",
      "cache-control": "public, max-age=86400"
    }
  });
