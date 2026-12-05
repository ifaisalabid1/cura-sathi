import { z } from "zod";
import {
  mediaId,
  optionalText,
  richText,
  seoFields,
  slugField,
  sortOrder
} from "../shared/fields.ts";

export const specialityInput = z.object({
  name: z.string().trim().min(2).max(100),
  slug: slugField,
  summary: optionalText(300),
  imageId: mediaId,
  sortOrder,
  content: richText,
  ...seoFields
});

export type SpecialityInput = z.output<typeof specialityInput>;
