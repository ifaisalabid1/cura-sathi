import { z } from "zod";
import { publishStatus } from "#lib/server/db/schema/index.ts";

export const PAGE_SIZE = 25;

/** Admin list filters from the URL. Bad values fall back to defaults instead of erroring. */
export const listQuery = z.object({
  q: z.string().trim().max(100).catch(""),
  status: z.enum(publishStatus.enumValues).optional().catch(undefined),
  page: z.coerce.number<string>().int().min(1).max(10_000).catch(1)
});

export type ListQuery = z.output<typeof listQuery>;

export type Page<T> = {
  items: T[];
  total: number;
  page: number;
  pageSize: number;
};

/** Reads list filters from `?q=…&status=…&page=…`. */
export function parseListQuery(url: URL): ListQuery {
  return listQuery.parse(Object.fromEntries(url.searchParams));
}

/** `%term%` for `ilike`, with the user's `%`, `_` and `\` matched literally. */
export function containsPattern(term: string): string {
  return `%${term.replace(/[\\%_]/g, "\\$&")}%`;
}
