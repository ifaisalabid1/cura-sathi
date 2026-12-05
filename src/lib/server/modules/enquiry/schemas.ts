import { z } from "zod";
import { enquiryStatus } from "#lib/server/db/schema/index.ts";
import { optionalInt, optionalText } from "../shared/fields.ts";
import { isSupportedCountry, toE164 } from "./phone.ts";

const optionalId = z.uuid().nullable().default(null);

/** Who the patient is and how to reach them: shared by the public form and staff forms. */
const patientFields = {
  fullName: z
    .string()
    .trim()
    .min(2, "Enter the patient's full name.")
    .max(100, "Use at most 100 characters."),
  /** ISO 3166-1 alpha-2 country the patient lives in. */
  countryCode: z.string().trim().toUpperCase().refine(isSupportedCountry, "Choose your country."),
  phone: z.string().trim().min(1, "Enter a phone number.").max(30, "This number is too long."),
  /**
   * A checkbox. Browsers don't send unticked boxes at all, so the default must be
   * `false`; forms that want it ticked set that as their starting value.
   */
  whatsappAvailable: z.boolean().default(false),
  patientAge: optionalInt(0, 120),
  /** The treatment, hospital or doctor the enquiry is about. */
  treatmentId: optionalId,
  hospitalId: optionalId,
  doctorId: optionalId
};

/** The phone must be valid for the chosen country, or include its own country code. */
function hasValidPhone({ phone, countryCode }: { phone: string; countryCode: string }): boolean {
  return isSupportedCountry(countryCode) && toE164(phone, countryCode) !== undefined;
}

const invalidPhone = {
  message: "Enter a valid phone number, with the country code if it isn't from your country.",
  path: ["phone"],
  // Only once the phone and country passed their own checks, so the field shows one error.
  when: ({ issues }: { issues: { path?: PropertyKey[] }[] }) =>
    !issues.some(({ path }) => path?.[0] === "phone" || path?.[0] === "countryCode")
};

/**
 * A ticked consent box. Not `z.literal(true).default(false)`: zod returns a default
 * without checking it, so an unticked box would pass.
 */
const consent = (message: string) =>
  z
    .boolean()
    .default(false)
    .refine((agreed) => agreed, message);

const email = z
  .string()
  .trim()
  .toLowerCase()
  .max(254)
  .pipe(z.email("Enter a valid email address."));

/** Blank is allowed (stored as `null`), e.g. for a lead that arrived on WhatsApp. */
const optionalEmail = z
  .string()
  .trim()
  .toLowerCase()
  .max(254)
  .refine((value) => value === "" || z.email().safeParse(value).success, {
    message: "Enter a valid email address."
  })
  .nullable()
  .default(null)
  .transform((value) => value || null);

/** The public enquiry form. */
export const enquiryInput = z
  .object({
    ...patientFields,
    email,
    message: optionalText(2000),
    consent: consent("Please accept the privacy notice to continue."),
    landingPage: optionalText(500),
    referrer: optionalText(500),
    utmSource: optionalText(100),
    utmMedium: optionalText(100),
    utmCampaign: optionalText(100)
  })
  .refine(hasValidPhone, invalidPhone);

export type EnquiryInput = z.output<typeof enquiryInput>;

/** Inbox filters from the URL. Bad values fall back to defaults instead of erroring. */
export const enquiryListQuery = z.object({
  q: z.string().trim().max(100).catch(""),
  status: z.enum(enquiryStatus.enumValues).optional().catch(undefined),
  /** `me`, `unassigned` or a staff user id. */
  assignee: z.string().trim().min(1).max(64).optional().catch(undefined),
  page: z.coerce.number<string>().int().min(1).max(10_000).catch(1)
});

export type EnquiryListQuery = z.output<typeof enquiryListQuery>;

export function parseEnquiryListQuery(url: URL): EnquiryListQuery {
  return enquiryListQuery.parse(Object.fromEntries(url.searchParams));
}

export const statusChangeInput = z
  .object({
    status: z.enum(enquiryStatus.enumValues),
    lostReason: optionalText(300)
  })
  .refine(({ status, lostReason }) => status !== "lost" || lostReason !== null, {
    message: "Say why the case was lost.",
    path: ["lostReason"]
  });

export type StatusChangeInput = z.output<typeof statusChangeInput>;

export const assignInput = z.object({
  /** Blank unassigns the case. */
  assigneeId: optionalText(64)
});

export const noteInput = z.object({
  body: z.string().trim().min(1, "Write a note.").max(5000)
});

/** A lead that reached the team another way and is logged by a staff member. */
export const staffEnquiryInput = z
  .object({
    ...patientFields,
    email: optionalEmail,
    message: optionalText(2000),
    source: z.enum(["whatsapp", "phone", "email", "referral"], "Choose where the lead came from."),
    consent: consent("Confirm the patient agreed to the privacy notice.")
  })
  .refine(hasValidPhone, invalidPhone);

export type StaffEnquiryInput = z.output<typeof staffEnquiryInput>;

/**
 * Corrections to the patient's details. Their original message is kept as sent;
 * the team adds context as notes.
 */
export const enquiryDetailsInput = z
  .object({ ...patientFields, email: optionalEmail })
  .refine(hasValidPhone, invalidPhone);

export type EnquiryDetailsInput = z.output<typeof enquiryDetailsInput>;
