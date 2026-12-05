import { char, index, pgTable, text, uuid } from "drizzle-orm/pg-core";
import { id, publishing, richContent, seo, slugCheck, timestamps } from "../columns.ts";
import { media } from "./media.ts";

export const city = pgTable(
  "city",
  {
    id: id(),
    name: text().notNull(),
    slug: text().notNull().unique(),
    state: text().notNull(),
    countryCode: char({ length: 2 }).notNull().default("IN"),
    summary: text(),
    imageId: uuid().references(() => media.id, { onDelete: "set null" }),
    ...richContent,
    ...seo,
    ...publishing,
    ...timestamps
  },
  (t) => [slugCheck("city_slug_format", t.slug), index("city_status_idx").on(t.status)]
);
