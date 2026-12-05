import { z } from "zod";
import { sortOrder } from "../shared/fields.ts";

/**
 * A question for one treatment, hospital or speciality page, or for the general
 * FAQ page when none is chosen.
 */
export const faqInput = z
  .object({
    question: z.string().trim().min(5).max(250),
    /** Plain text: it also goes into the page's FAQPage structured data. */
    answer: z.string().trim().min(5).max(2000),
    treatmentId: z.uuid().nullable().default(null),
    hospitalId: z.uuid().nullable().default(null),
    specialityId: z.uuid().nullable().default(null),
    sortOrder
  })
  .refine(
    ({ treatmentId, hospitalId, specialityId }) =>
      [treatmentId, hospitalId, specialityId].filter(Boolean).length <= 1,
    { message: "Show this question on one page only.", path: ["treatmentId"] }
  );

export type FaqInput = z.output<typeof faqInput>;
