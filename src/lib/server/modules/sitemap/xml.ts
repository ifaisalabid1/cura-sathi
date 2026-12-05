const XML_ENTITIES: Record<string, string> = {
  "&": "&amp;",
  "<": "&lt;",
  ">": "&gt;",
  '"': "&quot;",
  "'": "&apos;"
};

const escapeXml = (value: string) => value.replace(/[&<>"']/g, (char) => XML_ENTITIES[char]);

const XML_DECLARATION = '<?xml version="1.0" encoding="UTF-8"?>';
const SITEMAP_NAMESPACE = "http://www.sitemaps.org/schemas/sitemap/0.9";

function entryXml(tag: "sitemap" | "url", loc: string, lastModified: Date | null): string {
  const lastmod = lastModified ? `<lastmod>${lastModified.toISOString()}</lastmod>` : "";
  return `<${tag}><loc>${escapeXml(loc)}</loc>${lastmod}</${tag}>`;
}

/** `<sitemapindex>` listing sitemap files by absolute URL. */
export function sitemapIndexXml(entries: { loc: string; lastModified: Date | null }[]): string {
  const items = entries.map(({ loc, lastModified }) => entryXml("sitemap", loc, lastModified));
  return `${XML_DECLARATION}\n<sitemapindex xmlns="${SITEMAP_NAMESPACE}">${items.join("")}</sitemapindex>\n`;
}

/** `<urlset>` listing pages by absolute URL. */
export function urlSetXml(entries: { loc: string; lastModified: Date }[]): string {
  const items = entries.map(({ loc, lastModified }) => entryXml("url", loc, lastModified));
  return `${XML_DECLARATION}\n<urlset xmlns="${SITEMAP_NAMESPACE}">${items.join("")}</urlset>\n`;
}

/** Cached for an hour by browsers and crawlers. */
export function xmlResponse(body: string): Response {
  return new Response(body, {
    headers: {
      "content-type": "application/xml; charset=utf-8",
      "cache-control": "public, max-age=3600"
    }
  });
}
