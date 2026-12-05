import { sql } from "drizzle-orm";
import {
  boolean,
  char,
  check,
  index,
  inet,
  integer,
  jsonb,
  pgTable,
  primaryKey,
  smallint,
  text,
  timestamp,
  uuid
} from "drizzle-orm/pg-core";
import { id, timestamps } from "../columns.ts";
import { user } from "./auth.ts";
import { doctor, hospital, treatment } from "./catalogue.ts";
import { enquirySource, enquiryStatus } from "./enums.ts";
import { media } from "./media.ts";

/** Marketing attribution captured when the enquiry form is submitted. */
export type EnquiryAttribution = {
  landingPage?: string;
  referrer?: string;
  utmSource?: string;
  utmMedium?: string;
  utmCampaign?: string;
};

export const enquiry = pgTable(
  "enquiry",
  {
    id: id(),
    /** Human-friendly case number shown to staff and patients, e.g. BC-1001. */
    number: integer().notNull().unique().generatedAlwaysAsIdentity({ startWith: 1001 }),
    fullName: text().notNull(),
    /** Stored lowercase. Optional for leads staff log by hand (a WhatsApp lead may have none). */
    email: text(),
    /** E.164, e.g. +8801712345678. */
    phone: text().notNull(),
    whatsappAvailable: boolean().notNull().default(true),
    /** ISO 3166-1 alpha-2 country the patient lives in. */
    countryCode: char({ length: 2 }).notNull(),
    patientAge: smallint(),
    message: text(),
    treatmentId: uuid().references(() => treatment.id, { onDelete: "set null" }),
    hospitalId: uuid().references(() => hospital.id, { onDelete: "set null" }),
    doctorId: uuid().references(() => doctor.id, { onDelete: "set null" }),
    source: enquirySource().notNull().default("website"),
    attribution: jsonb().$type<EnquiryAttribution>(),
    status: enquiryStatus().notNull().default("new"),
    assignedToId: text().references(() => user.id, { onDelete: "set null" }),
    lostReason: text(),
    /** When the patient accepted the privacy notice (DPDP Act consent). */
    consentAt: timestamp({ withTimezone: true }).notNull(),
    ipAddress: inet(),
    userAgent: text(),
    ...timestamps
  },
  (t) => [
    check("enquiry_phone_e164", sql`${t.phone} ~ '^\\+[1-9][0-9]{6,14}$'`),
    check("enquiry_country_code", sql`${t.countryCode} ~ '^[A-Z]{2}$'`),
    check("enquiry_patient_age", sql`${t.patientAge} between 0 and 120`),
    index("enquiry_status_created_idx").on(t.status, t.createdAt.desc()),
    index("enquiry_assigned_to_idx").on(t.assignedToId),
    index("enquiry_email_idx").on(t.email),
    index("enquiry_phone_idx").on(t.phone),
    index("enquiry_treatment_idx").on(t.treatmentId),
    index("enquiry_hospital_idx").on(t.hospitalId),
    index("enquiry_doctor_idx").on(t.doctorId)
  ]
);

/** Internal case notes. Never shown to patients. */
export const enquiryNote = pgTable(
  "enquiry_note",
  {
    id: id(),
    enquiryId: uuid()
      .notNull()
      .references(() => enquiry.id, { onDelete: "cascade" }),
    authorId: text().references(() => user.id, { onDelete: "set null" }),
    body: text().notNull(),
    createdAt: timestamps.createdAt
  },
  (t) => [index("enquiry_note_enquiry_idx").on(t.enquiryId, t.createdAt)]
);

/** Medical reports sent by the patient. The files live in the private bucket. */
export const enquiryAttachment = pgTable(
  "enquiry_attachment",
  {
    enquiryId: uuid()
      .notNull()
      .references(() => enquiry.id, { onDelete: "cascade" }),
    mediaId: uuid()
      .notNull()
      .references(() => media.id, { onDelete: "restrict" })
  },
  (t) => [
    primaryKey({ columns: [t.enquiryId, t.mediaId] }),
    index("enquiry_attachment_media_idx").on(t.mediaId)
  ]
);
