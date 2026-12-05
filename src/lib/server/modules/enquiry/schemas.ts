import { z } from "zod";
import { optionalInt, optionalText } from "../shared/fields.ts";
import { isSupportedCountry, toE164 } from "./phone.ts";

const optionalId = z.uuid().nullable().default(null);

/** The public enquiry form. */
export const enquiryInput = z
  .object({
    fullName: z.string().trim().min(2).max(100),
    email: z.string().trim().toLowerCase().max(254).pipe(z.email("Enter a valid email address.")),
    /** ISO 3166-1 alpha-2 country the patient lives in. */
    countryCode: z.string().trim().toUpperCase().refine(isSupportedCountry, "Choose your country."),
    phone: z.string().trim().min(5).max(30),
    whatsappAvailable: z.boolean().default(true),
    patientAge: optionalInt(0, 120),
    message: optionalText(2000),
    /** The page the form was sent from, if it was a treatment, hospital or doctor page. */
    treatmentId: optionalId,
    hospitalId: optionalId,
    doctorId: optionalId,
    consent: z
      .literal(true, "Please accept the privacy notice to continue.")
      .default(false as true),
    landingPage: optionalText(500),
    referrer: optionalText(500),
    utmSource: optionalText(100),
    utmMedium: optionalText(100),
    utmCampaign: optionalText(100)
  })
  .refine(
    ({ phone, countryCode }) =>
      isSupportedCountry(countryCode) && toE164(phone, countryCode) !== undefined,
    {
      message: "Enter a valid phone number, with the country code if it isn't from your country.",
      path: ["phone"]
    }
  );

export type EnquiryInput = z.output<typeof enquiryInput>;
