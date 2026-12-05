import { sql } from "drizzle-orm";
import { check, integer, pgTable, text, uniqueIndex } from "drizzle-orm/pg-core";
import { id, timestamps } from "../columns.ts";
import { user } from "./auth.ts";
import { mediaVisibility } from "./enums.ts";

/** Every file stored in R2. `visibility` decides the bucket; the key is unique within it. */
export const media = pgTable(
  "media",
  {
    id: id(),
    visibility: mediaVisibility().notNull(),
    key: text().notNull(),
    mimeType: text().notNull(),
    sizeBytes: integer().notNull(),
    /** Pixel dimensions of images, so pages can reserve space and avoid layout shift. */
    width: integer(),
    height: integer(),
    /** Alt text for public images (accessibility and image SEO). */
    alt: text(),
    /** Original file name, shown to staff only. */
    originalName: text(),
    uploadedById: text().references(() => user.id, { onDelete: "set null" }),
    createdAt: timestamps.createdAt
  },
  (t) => [
    uniqueIndex("media_visibility_key_idx").on(t.visibility, t.key),
    check("media_size_positive", sql`${t.sizeBytes} > 0`),
    check("media_dimensions_pair", sql`(${t.width} is null) = (${t.height} is null)`)
  ]
);
