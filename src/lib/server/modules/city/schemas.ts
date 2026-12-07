import { z } from "zod";
import { mediaId, optionalText, richText, seoFields, slugField } from "../shared/fields.ts";

export const cityInput = z.object({
  name: z
    .string()
    .trim()
    .min(2, "Enter a name of at least 2 characters.")
    .max(100, "Use at most 100 characters."),
  slug: slugField,
  state: z
    .string()
    .trim()
    .min(2, "Enter the state, e.g. Maharashtra.")
    .max(100, "Use at most 100 characters."),
  summary: optionalText(300),
  imageId: mediaId,
  content: richText,
  ...seoFields
});

export type CityInput = z.output<typeof cityInput>;
