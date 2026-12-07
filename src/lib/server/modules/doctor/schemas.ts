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

export const doctorInput = z
  .object({
    name: z
      .string()
      .trim()
      .min(2, "Enter a name of at least 2 characters.")
      .max(120, "Use at most 120 characters."),
    slug: slugField,
    /** e.g. "Senior Consultant, Orthopaedics". */
    designation: optionalText(150),
    /** e.g. "MBBS, MS (Ortho), FRCS". */
    qualifications: optionalText(250),
    experienceYears: optionalInt(0, 70),
    /** e.g. `English`, `Hindi`, `Arabic`, `Bengali`. */
    languages: labelList(15, 30),
    summary: optionalText(300),
    photoId: mediaId,
    featured: z.boolean().default(false),
    specialityIds: idList(20),
    hospitalIds: idList(10),
    /** Shown first on the profile; must be one of `hospitalIds`. */
    primaryHospitalId: z.uuid().nullable().default(null),
    content: richText,
    ...seoFields
  })
  .refine(
    ({ hospitalIds, primaryHospitalId }) =>
      primaryHospitalId === null
        ? hospitalIds.length === 0
        : hospitalIds.includes(primaryHospitalId),
    {
      message: "Choose the main hospital from the doctor's hospitals.",
      path: ["primaryHospitalId"]
    }
  );

export type DoctorInput = z.output<typeof doctorInput>;
