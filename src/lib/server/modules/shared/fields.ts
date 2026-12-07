import { z } from "zod";
import { InvalidRichText, normaliseRichText } from "#lib/server/rich-text.ts";

/** Optional free text. Trims it and stores blank input as `null`. */
export const optionalText = (max: number) =>
  z
    .string()
    .trim()
    .max(max, `Use at most ${max} characters.`)
    .nullable()
    .default(null)
    .transform((value) => value || null);

/** Optional whole number. A blank form field becomes `null`. */
export const optionalInt = (min: number, max: number) =>
  z
    .int("Enter a whole number.")
    .min(min, `Enter ${min} or more.`)
    .max(max, `Enter ${max} or less.`)
    .nullable()
    .default(null);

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
    .array(
      z
        .string()
        .trim()
        .min(2, "Use at least 2 characters for each.")
        .max(maxLength, `Use at most ${maxLength} characters for each.`)
    )
    .max(maxItems, `Add at most ${maxItems}.`)
    .default([])
    .refine(isUnique, "Remove the duplicate.");

/** Position in a list: lower numbers come first. */
export const sortOrder = z.coerce
  .number<string | number>("Enter a whole number.")
  .int("Enter a whole number.")
  .min(0, "Enter 0 or more.")
  .max(999, "Enter 999 or less.")
  .default(0);

/** URL slug. Blank means "make it from the name". */
export const slugField = z
  .string()
  .trim()
  .toLowerCase()
  .max(100, "Use at most 100 characters.")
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

/**
 * A Tiptap document from the editor, posted as JSON. Checked against the editor's
 * schema and stored in canonical form; an empty document becomes `null`.
 */
export const richText = z
  .record(z.string(), z.unknown())
  .nullable()
  .default(null)
  .transform((value, ctx) => {
    if (value === null) return null;

    try {
      return normaliseRichText(value);
    } catch (err) {
      if (!(err instanceof InvalidRichText)) throw err;
      ctx.addIssue({ code: "custom", message: err.message });
      return z.NEVER;
    }
  });
