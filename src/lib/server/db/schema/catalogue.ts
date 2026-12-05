import { sql, type SQL } from "drizzle-orm";
import {
  boolean,
  index,
  pgTable,
  primaryKey,
  smallint,
  text,
  uniqueIndex,
  uuid
} from "drizzle-orm/pg-core";
import { id, publishing, richContent, seo, slugCheck, timestamps, tsvector } from "../columns.ts";
import { city } from "./locations.ts";
import { media } from "./media.ts";

/** Weighted English search document: `a` ranks above `b`. */
const searchDocument = (a: SQL, b: SQL): SQL =>
  sql`setweight(to_tsvector('english', coalesce(${a}, '')), 'A') || setweight(to_tsvector('english', coalesce(${b}, '')), 'B')`;

/* ---------------------------------- Specialities ---------------------------------- */

export const speciality = pgTable(
  "speciality",
  {
    id: id(),
    name: text().notNull(),
    slug: text().notNull().unique(),
    summary: text(),
    imageId: uuid().references(() => media.id, { onDelete: "set null" }),
    sortOrder: smallint().notNull().default(0),
    ...richContent,
    ...seo,
    ...publishing,
    ...timestamps,
    search: tsvector()
      .notNull()
      .generatedAlwaysAs((): SQL =>
        searchDocument(sql`${speciality.name}`, sql`${speciality.summary}`)
      )
  },
  (t) => [
    slugCheck("speciality_slug_format", t.slug),
    index("speciality_search_idx").using("gin", t.search)
  ]
);

/* ----------------------------------- Treatments ----------------------------------- */

export const treatment = pgTable(
  "treatment",
  {
    id: id(),
    specialityId: uuid()
      .notNull()
      .references(() => speciality.id, { onDelete: "restrict" }),
    name: text().notNull(),
    slug: text().notNull().unique(),
    summary: text(),
    /** Typical nights in hospital. */
    hospitalStayDays: smallint(),
    /** Typical total stay in India, including recovery. */
    totalStayDays: smallint(),
    imageId: uuid().references(() => media.id, { onDelete: "set null" }),
    ...richContent,
    ...seo,
    ...publishing,
    ...timestamps,
    search: tsvector()
      .notNull()
      .generatedAlwaysAs((): SQL =>
        searchDocument(sql`${treatment.name}`, sql`${treatment.summary}`)
      )
  },
  (t) => [
    slugCheck("treatment_slug_format", t.slug),
    index("treatment_speciality_idx").on(t.specialityId),
    index("treatment_search_idx").using("gin", t.search)
  ]
);

/* ----------------------------------- Hospitals ------------------------------------ */

export const hospital = pgTable(
  "hospital",
  {
    id: id(),
    cityId: uuid()
      .notNull()
      .references(() => city.id, { onDelete: "restrict" }),
    name: text().notNull(),
    slug: text().notNull().unique(),
    address: text(),
    establishedYear: smallint(),
    bedCount: smallint(),
    /** e.g. `JCI`, `NABH`, `NABL`. */
    accreditations: text()
      .array()
      .notNull()
      .default(sql`'{}'::text[]`),
    summary: text(),
    logoId: uuid().references(() => media.id, { onDelete: "set null" }),
    coverImageId: uuid().references(() => media.id, { onDelete: "set null" }),
    featured: boolean().notNull().default(false),
    ...richContent,
    ...seo,
    ...publishing,
    ...timestamps,
    search: tsvector()
      .notNull()
      .generatedAlwaysAs((): SQL => searchDocument(sql`${hospital.name}`, sql`${hospital.summary}`))
  },
  (t) => [
    slugCheck("hospital_slug_format", t.slug),
    index("hospital_city_idx").on(t.cityId),
    index("hospital_search_idx").using("gin", t.search)
  ]
);

/* ------------------------------------ Doctors ------------------------------------- */

export const doctor = pgTable(
  "doctor",
  {
    id: id(),
    name: text().notNull(),
    slug: text().notNull().unique(),
    /** e.g. "Senior Consultant, Orthopaedics". */
    designation: text(),
    /** e.g. "MBBS, MS (Ortho), FRCS". */
    qualifications: text(),
    experienceYears: smallint(),
    /** Languages spoken with patients, e.g. `English`, `Hindi`, `Arabic`, `Bengali`. */
    languages: text()
      .array()
      .notNull()
      .default(sql`'{}'::text[]`),
    summary: text(),
    photoId: uuid().references(() => media.id, { onDelete: "set null" }),
    featured: boolean().notNull().default(false),
    ...richContent,
    ...seo,
    ...publishing,
    ...timestamps,
    search: tsvector()
      .notNull()
      .generatedAlwaysAs((): SQL => searchDocument(sql`${doctor.name}`, sql`${doctor.summary}`))
  },
  (t) => [
    slugCheck("doctor_slug_format", t.slug),
    index("doctor_search_idx").using("gin", t.search)
  ]
);

/* ------------------------------ Many-to-many links -------------------------------- */

/** Ordered photo gallery on a hospital page. */
export const hospitalImage = pgTable(
  "hospital_image",
  {
    hospitalId: uuid()
      .notNull()
      .references(() => hospital.id, { onDelete: "cascade" }),
    mediaId: uuid()
      .notNull()
      .references(() => media.id, { onDelete: "cascade" }),
    sortOrder: smallint().notNull().default(0)
  },
  (t) => [
    primaryKey({ columns: [t.hospitalId, t.mediaId] }),
    index("hospital_image_media_idx").on(t.mediaId)
  ]
);

export const hospitalSpeciality = pgTable(
  "hospital_speciality",
  {
    hospitalId: uuid()
      .notNull()
      .references(() => hospital.id, { onDelete: "cascade" }),
    specialityId: uuid()
      .notNull()
      .references(() => speciality.id, { onDelete: "cascade" })
  },
  (t) => [
    primaryKey({ columns: [t.hospitalId, t.specialityId] }),
    index("hospital_speciality_speciality_idx").on(t.specialityId)
  ]
);

export const hospitalTreatment = pgTable(
  "hospital_treatment",
  {
    hospitalId: uuid()
      .notNull()
      .references(() => hospital.id, { onDelete: "cascade" }),
    treatmentId: uuid()
      .notNull()
      .references(() => treatment.id, { onDelete: "cascade" })
  },
  (t) => [
    primaryKey({ columns: [t.hospitalId, t.treatmentId] }),
    index("hospital_treatment_treatment_idx").on(t.treatmentId)
  ]
);

export const doctorHospital = pgTable(
  "doctor_hospital",
  {
    doctorId: uuid()
      .notNull()
      .references(() => doctor.id, { onDelete: "cascade" }),
    hospitalId: uuid()
      .notNull()
      .references(() => hospital.id, { onDelete: "cascade" }),
    /** The hospital shown first on the doctor's profile. */
    isPrimary: boolean().notNull().default(false)
  },
  (t) => [
    primaryKey({ columns: [t.doctorId, t.hospitalId] }),
    index("doctor_hospital_hospital_idx").on(t.hospitalId),
    // At most one primary hospital per doctor.
    uniqueIndex("doctor_hospital_one_primary_idx")
      .on(t.doctorId)
      .where(sql`${t.isPrimary}`)
  ]
);

export const doctorSpeciality = pgTable(
  "doctor_speciality",
  {
    doctorId: uuid()
      .notNull()
      .references(() => doctor.id, { onDelete: "cascade" }),
    specialityId: uuid()
      .notNull()
      .references(() => speciality.id, { onDelete: "cascade" })
  },
  (t) => [
    primaryKey({ columns: [t.doctorId, t.specialityId] }),
    index("doctor_speciality_speciality_idx").on(t.specialityId)
  ]
);
