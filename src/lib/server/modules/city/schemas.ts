import { z } from "zod";
import { mediaId, optionalText, seoFields, slugField } from "../shared/fields.ts";

export const cityInput = z.object({
  name: z.string().trim().min(2).max(100),
  slug: slugField,
  state: z.string().trim().min(2).max(100),
  summary: optionalText(300),
  imageId: mediaId,
  ...seoFields
});

export type CityInput = z.output<typeof cityInput>;
