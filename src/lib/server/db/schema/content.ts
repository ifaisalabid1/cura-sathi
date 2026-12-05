import { sql, type SQL } from "drizzle-orm";
import { boolean, char, check, index, pgTable, smallint, text, uuid } from "drizzle-orm/pg-core";
import { id, publishing, richContent, seo, slugCheck, timestamps, tsvector } from "../columns.ts";
import { user } from "./auth.ts";
import { doctor, hospital, speciality, treatment } from "./catalogue.ts";
import { publishStatus } from "./enums.ts";
import { media } from "./media.ts";

/* -------------------------------------- FAQs -------------------------------------- */

/**
 * Shown on a treatment, hospital or speciality page (and in its FAQPage JSON-LD),
 * or on the general /faq page when no parent is set.
 */
export const faq = pgTable(
  "faq",
  {
    id: id(),
    question: text().notNull(),
    answer: text().notNull(),
    treatmentId: uuid().references(() => treatment.id, { onDelete: "cascade" }),
    hospitalId: uuid().references(() => hospital.id, { onDelete: "cascade" }),
    specialityId: uuid().references(() => speciality.id, { onDelete: "cascade" }),
    sortOrder: smallint().notNull().default(0),
    status: publishStatus().notNull().default("draft"),
    ...timestamps
  },
  (t) => [
    check(
      "faq_single_parent",
      sql`num_nonnulls(${t.treatmentId}, ${t.hospitalId}, ${t.specialityId}) <= 1`
    ),
    index("faq_treatment_idx").on(t.treatmentId),
    index("faq_hospital_idx").on(t.hospitalId),
    index("faq_speciality_idx").on(t.specialityId)
  ]
);

/* ---------------------------------- Testimonials ---------------------------------- */

export const testimonial = pgTable(
  "testimonial",
  {
    id: id(),
    patientName: text().notNull(),
    /** ISO 3166-1 alpha-2, e.g. BD, NG, IQ. */
    countryCode: char({ length: 2 }),
    quote: text().notNull(),
    rating: smallint(),
    photoId: uuid().references(() => media.id, { onDelete: "set null" }),
    /** YouTube or other video URL. */
    videoUrl: text(),
    treatmentId: uuid().references(() => treatment.id, { onDelete: "set null" }),
    hospitalId: uuid().references(() => hospital.id, { onDelete: "set null" }),
    /** Written consent from the patient to publish their story. */
    hasConsent: boolean().notNull().default(false),
    featured: boolean().notNull().default(false),
    sortOrder: smallint().notNull().default(0),
    status: publishStatus().notNull().default("draft"),
    ...timestamps
  },
  (t) => [
    check("testimonial_rating", sql`${t.rating} between 1 and 5`),
    check("testimonial_consent", sql`${t.status} <> 'published' or ${t.hasConsent}`),
    index("testimonial_treatment_idx").on(t.treatmentId),
    index("testimonial_hospital_idx").on(t.hospitalId)
  ]
);

/* ------------------------------------- Blog -------------------------------------- */

export const blogPost = pgTable(
  "blog_post",
  {
    id: id(),
    title: text().notNull(),
    slug: text().notNull().unique(),
    excerpt: text(),
    coverImageId: uuid().references(() => media.id, { onDelete: "set null" }),
    specialityId: uuid().references(() => speciality.id, { onDelete: "set null" }),
    authorId: text().references(() => user.id, { onDelete: "set null" }),
    /** Doctor who medically reviewed the article (E-E-A-T for health content). */
    reviewedById: uuid().references(() => doctor.id, { onDelete: "set null" }),
    ...richContent,
    ...seo,
    ...publishing,
    ...timestamps,
    search: tsvector()
      .notNull()
      .generatedAlwaysAs(
        (): SQL =>
          sql`setweight(to_tsvector('english', coalesce(${blogPost.title}, '')), 'A') || setweight(to_tsvector('english', coalesce(${blogPost.excerpt}, '')), 'B')`
      )
  },
  (t) => [
    slugCheck("blog_post_slug_format", t.slug),
    index("blog_post_status_published_idx").on(t.status, t.publishedAt.desc()),
    index("blog_post_speciality_idx").on(t.specialityId),
    index("blog_post_search_idx").using("gin", t.search)
  ]
);
