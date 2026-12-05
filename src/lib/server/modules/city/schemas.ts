import { z } from "zod";
import { mediaId, optionalText, richText, seoFields, slugField } from "../shared/fields.ts";

export const cityInput = z.object({
  name: z.string().trim().min(2).max(100),
  slug: slugField,
  state: z.string().trim().min(2).max(100),
  summary: optionalText(300),
  imageId: mediaId,
  content: richText,
  ...seoFields
});

export type CityInput = z.output<typeof cityInput>;
