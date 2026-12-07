import { z } from "zod";
import {
  mediaId,
  optionalInt,
  optionalText,
  richText,
  seoFields,
  slugField
} from "../shared/fields.ts";

export const treatmentInput = z
  .object({
    name: z
      .string()
      .trim()
      .min(2, "Enter a name of at least 2 characters.")
      .max(120, "Use at most 120 characters."),
    slug: slugField,
    specialityId: z.uuid("Choose a speciality."),
    summary: optionalText(300),
    /** Typical nights in hospital. */
    hospitalStayDays: optionalInt(0, 90),
    /** Typical total stay in India, including recovery. */
    totalStayDays: optionalInt(1, 180),
    imageId: mediaId,
    content: richText,
    ...seoFields
  })
  .refine(
    ({ hospitalStayDays, totalStayDays }) =>
      hospitalStayDays === null || totalStayDays === null || totalStayDays >= hospitalStayDays,
    { message: "The total stay can't be shorter than the hospital stay.", path: ["totalStayDays"] }
  );

export type TreatmentInput = z.output<typeof treatmentInput>;
