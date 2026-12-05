import { char, index, pgTable, text } from "drizzle-orm/pg-core";
import { id, publishing, richContent, seo, slugCheck, timestamps } from "../columns.ts";

export const city = pgTable(
  "city",
  {
    id: id(),
    name: text().notNull(),
    slug: text().notNull().unique(),
    state: text().notNull(),
    countryCode: char({ length: 2 }).notNull().default("IN"),
    summary: text(),
    ...richContent,
    ...seo,
    ...publishing,
    ...timestamps
  },
  (t) => [slugCheck("city_slug_format", t.slug), index("city_status_idx").on(t.status)]
);
