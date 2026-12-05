import { relations } from "drizzle-orm";
import { user } from "./auth.ts";
import { city } from "./locations.ts";
import {
  doctor,
  doctorHospital,
  doctorSpeciality,
  hospital,
  hospitalSpeciality,
  hospitalTreatment,
  speciality,
  treatment
} from "./catalogue.ts";
import { blogPost, faq, testimonial } from "./content.ts";
import { enquiry, enquiryNote } from "./leads.ts";
import { auditLog } from "./system.ts";

export const cityRelations = relations(city, ({ many }) => ({
  hospitals: many(hospital)
}));

export const specialityRelations = relations(speciality, ({ many }) => ({
  treatments: many(treatment),
  hospitals: many(hospitalSpeciality),
  doctors: many(doctorSpeciality),
  faqs: many(faq),
  blogPosts: many(blogPost)
}));

export const treatmentRelations = relations(treatment, ({ one, many }) => ({
  speciality: one(speciality, { fields: [treatment.specialityId], references: [speciality.id] }),
  hospitals: many(hospitalTreatment),
  faqs: many(faq),
  testimonials: many(testimonial)
}));

export const hospitalRelations = relations(hospital, ({ one, many }) => ({
  city: one(city, { fields: [hospital.cityId], references: [city.id] }),
  specialities: many(hospitalSpeciality),
  treatments: many(hospitalTreatment),
  doctors: many(doctorHospital),
  faqs: many(faq),
  testimonials: many(testimonial)
}));

export const doctorRelations = relations(doctor, ({ many }) => ({
  hospitals: many(doctorHospital),
  specialities: many(doctorSpeciality)
}));

export const hospitalSpecialityRelations = relations(hospitalSpeciality, ({ one }) => ({
  hospital: one(hospital, { fields: [hospitalSpeciality.hospitalId], references: [hospital.id] }),
  speciality: one(speciality, {
    fields: [hospitalSpeciality.specialityId],
    references: [speciality.id]
  })
}));

export const hospitalTreatmentRelations = relations(hospitalTreatment, ({ one }) => ({
  hospital: one(hospital, { fields: [hospitalTreatment.hospitalId], references: [hospital.id] }),
  treatment: one(treatment, { fields: [hospitalTreatment.treatmentId], references: [treatment.id] })
}));

export const doctorHospitalRelations = relations(doctorHospital, ({ one }) => ({
  doctor: one(doctor, { fields: [doctorHospital.doctorId], references: [doctor.id] }),
  hospital: one(hospital, { fields: [doctorHospital.hospitalId], references: [hospital.id] })
}));

export const doctorSpecialityRelations = relations(doctorSpeciality, ({ one }) => ({
  doctor: one(doctor, { fields: [doctorSpeciality.doctorId], references: [doctor.id] }),
  speciality: one(speciality, {
    fields: [doctorSpeciality.specialityId],
    references: [speciality.id]
  })
}));

/* ------------------------------------- Leads -------------------------------------- */

export const enquiryRelations = relations(enquiry, ({ one, many }) => ({
  treatment: one(treatment, { fields: [enquiry.treatmentId], references: [treatment.id] }),
  hospital: one(hospital, { fields: [enquiry.hospitalId], references: [hospital.id] }),
  doctor: one(doctor, { fields: [enquiry.doctorId], references: [doctor.id] }),
  assignedTo: one(user, { fields: [enquiry.assignedToId], references: [user.id] }),
  notes: many(enquiryNote)
}));

export const enquiryNoteRelations = relations(enquiryNote, ({ one }) => ({
  enquiry: one(enquiry, { fields: [enquiryNote.enquiryId], references: [enquiry.id] }),
  author: one(user, { fields: [enquiryNote.authorId], references: [user.id] })
}));

/* ------------------------------------ Content ------------------------------------- */

export const faqRelations = relations(faq, ({ one }) => ({
  treatment: one(treatment, { fields: [faq.treatmentId], references: [treatment.id] }),
  hospital: one(hospital, { fields: [faq.hospitalId], references: [hospital.id] }),
  speciality: one(speciality, { fields: [faq.specialityId], references: [speciality.id] })
}));

export const testimonialRelations = relations(testimonial, ({ one }) => ({
  treatment: one(treatment, { fields: [testimonial.treatmentId], references: [treatment.id] }),
  hospital: one(hospital, { fields: [testimonial.hospitalId], references: [hospital.id] })
}));

export const blogPostRelations = relations(blogPost, ({ one }) => ({
  speciality: one(speciality, { fields: [blogPost.specialityId], references: [speciality.id] }),
  author: one(user, { fields: [blogPost.authorId], references: [user.id] }),
  reviewedBy: one(doctor, { fields: [blogPost.reviewedById], references: [doctor.id] })
}));

/* ------------------------------------- System ------------------------------------- */

export const auditLogRelations = relations(auditLog, ({ one }) => ({
  actor: one(user, { fields: [auditLog.actorId], references: [user.id] })
}));
