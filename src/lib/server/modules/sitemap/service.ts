import { publicPath } from "#lib/public-paths.ts";
import { listPublished, summarisePublished, type PageTable } from "./repository.ts";

/** Each kind of public page gets its own sitemap files, e.g. `/sitemaps/hospitals/1.xml`. */
const SITEMAPS = {
  specialities: { table: "speciality", path: publicPath.speciality },
  treatments: { table: "treatment", path: publicPath.treatment },
  hospitals: { table: "hospital", path: publicPath.hospital },
  doctors: { table: "doctor", path: publicPath.doctor },
  cities: { table: "city", path: publicPath.city },
  blog: { table: "blogPost", path: publicPath.blogPost }
} as const satisfies Record<string, { table: PageTable; path: (slug: string) => string }>;

export type SitemapName = keyof typeof SITEMAPS;

/** Well under the 50,000 a sitemap may hold, so each response stays small. */
const URLS_PER_SITEMAP = 10_000;

export function isSitemapName(name: string): name is SitemapName {
  return Object.hasOwn(SITEMAPS, name);
}

export function sitemapPath(name: SitemapName, page: number): string {
  return `/sitemaps/${name}/${page}.xml`;
}

/** Every sitemap file, with when its pages last changed. Kinds with no live pages are left out. */
export async function getSitemapIndex(): Promise<{ path: string; lastModified: Date | null }[]> {
  const names = Object.keys(SITEMAPS) as SitemapName[];
  const summaries = await Promise.all(
    names.map(async (name) => ({ name, ...(await summarisePublished(SITEMAPS[name].table)) }))
  );

  return summaries.flatMap(({ name, total, lastModified }) =>
    Array.from({ length: Math.ceil(total / URLS_PER_SITEMAP) }, (_, index) => ({
      path: sitemapPath(name, index + 1),
      lastModified
    }))
  );
}

/** The live pages in one sitemap file, or `undefined` past the last file. */
export async function getSitemap(
  name: SitemapName,
  page: number
): Promise<{ path: string; lastModified: Date }[] | undefined> {
  const { table, path } = SITEMAPS[name];
  const entries = await listPublished(table, {
    limit: URLS_PER_SITEMAP,
    offset: (page - 1) * URLS_PER_SITEMAP
  });
  if (entries.length === 0 && page > 1) return undefined;

  return entries.map(({ slug, updatedAt }) => ({ path: path(slug), lastModified: updatedAt }));
}
