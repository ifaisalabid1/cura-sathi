import { z } from "zod";
import { mediaId, optionalText, richText, seoFields, slugField } from "../shared/fields.ts";

export const specialityInput = z.object({
  name: z.string().trim().min(2).max(100),
  slug: slugField,
  summary: optionalText(300),
  imageId: mediaId,
  /** Lower numbers are listed first. */
  sortOrder: z.coerce.number<string | number>().int().min(0).max(999).default(0),
  content: richText,
  ...seoFields
});

export type SpecialityInput = z.output<typeof specialityInput>;
