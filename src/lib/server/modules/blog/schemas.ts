import { z } from "zod";
import { mediaId, optionalText, richText, seoFields, slugField } from "../shared/fields.ts";

export const blogPostInput = z.object({
  title: z
    .string()
    .trim()
    .min(5, "Enter a title of at least 5 characters.")
    .max(150, "Use at most 150 characters."),
  slug: slugField,
  /** Shown on blog cards and used as the search-result description when none is set. */
  excerpt: optionalText(300),
  coverImageId: mediaId,
  /** Groups the post with a speciality's pages. */
  specialityId: z.uuid().nullable().default(null),
  /** Doctor who checked the post for medical accuracy. */
  reviewedById: z.uuid().nullable().default(null),
  content: richText,
  ...seoFields
});

export type BlogPostInput = z.output<typeof blogPostInput>;
