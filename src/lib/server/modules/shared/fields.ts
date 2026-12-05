import { z } from "zod";

/** Optional free text. Trims it and stores blank input as `null`. */
export const optionalText = (max: number) =>
  z
    .string()
    .trim()
    .max(max)
    .nullable()
    .default(null)
    .transform((value) => value || null);

/** Optional whole number. A blank form field becomes `null`. */
export const optionalInt = (min: number, max: number) =>
  z.int().min(min).max(max).nullable().default(null);

const isUnique = (items: string[]) => new Set(items).size === items.length;

/**
 * Selected records, e.g. a hospital's specialities, in the order picked.
 * A check (not a transform) keeps the field typed as an array, which Superforms
 * needs to read repeated form values.
 */
export const idList = (max: number) =>
  z.array(z.uuid()).max(max).default([]).refine(isUnique, "Each item can be chosen only once.");

/** Short labels such as languages or accreditations. */
export const labelList = (maxItems: number, maxLength: number) =>
  z
    .array(z.string().trim().min(2).max(maxLength))
    .max(maxItems)
    .default([])
    .refine(isUnique, "Remove the duplicate.");

/** URL slug. Blank means "make it from the name". */
export const slugField = z
  .string()
  .trim()
  .toLowerCase()
  .max(100)
  .regex(
    /^([a-z0-9]+(-[a-z0-9]+)*)?$/,
    "Use lowercase letters, numbers and single hyphens, e.g. knee-replacement."
  )
  .default("");

/** An image from the media library. */
export const mediaId = z.uuid().nullable().default(null);

/** Search-result title and description. Blank falls back to the page's name and summary. */
export const seoFields = {
  metaTitle: optionalText(70),
  metaDescription: optionalText(160)
};
