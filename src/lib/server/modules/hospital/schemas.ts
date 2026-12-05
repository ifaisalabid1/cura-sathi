import { z } from "zod";
import {
  idList,
  labelList,
  mediaId,
  optionalInt,
  optionalText,
  richText,
  seoFields,
  slugField
} from "../shared/fields.ts";

export const hospitalInput = z.object({
  name: z.string().trim().min(2).max(150),
  slug: slugField,
  cityId: z.uuid("Choose a city."),
  address: optionalText(300),
  establishedYear: optionalInt(1800, new Date().getFullYear()),
  bedCount: optionalInt(1, 10_000),
  /** e.g. `JCI`, `NABH`, `NABL`. */
  accreditations: labelList(10, 30),
  summary: optionalText(300),
  logoId: mediaId,
  coverImageId: mediaId,
  featured: z.boolean().default(false),
  specialityIds: idList(60),
  treatmentIds: idList(500),
  /** Photo gallery, in display order. */
  galleryImageIds: idList(30),
  content: richText,
  ...seoFields
});

export type HospitalInput = z.output<typeof hospitalInput>;
