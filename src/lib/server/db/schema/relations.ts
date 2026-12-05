import { relations } from "drizzle-orm";
import { user } from "./auth.ts";
import { city } from "./locations.ts";
import {
  doctor,
  doctorHospital,
  doctorSpeciality,
  hospital,
  hospitalImage,
  hospitalSpeciality,
  hospitalTreatment,
  speciality,
  treatment
} from "./catalogue.ts";
import { blogPost, faq, testimonial } from "./content.ts";
import { enquiry, enquiryAttachment, enquiryNote } from "./leads.ts";
import { media } from "./media.ts";
import { auditLog } from "./system.ts";

export const cityRelations = relations(city, ({ one, many }) => ({
  image: one(media, { fields: [city.imageId], references: [media.id] }),
  hospitals: many(hospital)
}));

export const specialityRelations = relations(speciality, ({ one, many }) => ({
  image: one(media, { fields: [speciality.imageId], references: [media.id] }),
  treatments: many(treatment),
  hospitals: many(hospitalSpeciality),
  doctors: many(doctorSpeciality),
  faqs: many(faq),
  blogPosts: many(blogPost)
}));

export const treatmentRelations = relations(treatment, ({ one, many }) => ({
  speciality: one(speciality, { fields: [treatment.specialityId], references: [speciality.id] }),
  image: one(media, { fields: [treatment.imageId], references: [media.id] }),
  hospitals: many(hospitalTreatment),
  faqs: many(faq),
  testimonials: many(testimonial)
}));

export const hospitalRelations = relations(hospital, ({ one, many }) => ({
  city: one(city, { fields: [hospital.cityId], references: [city.id] }),
  logo: one(media, { fields: [hospital.logoId], references: [media.id] }),
  coverImage: one(media, { fields: [hospital.coverImageId], references: [media.id] }),
  images: many(hospitalImage),
  specialities: many(hospitalSpeciality),
  treatments: many(hospitalTreatment),
  doctors: many(doctorHospital),
  faqs: many(faq),
  testimonials: many(testimonial)
}));

export const doctorRelations = relations(doctor, ({ one, many }) => ({
  photo: one(media, { fields: [doctor.photoId], references: [media.id] }),
  hospitals: many(doctorHospital),
  specialities: many(doctorSpeciality)
}));

export const hospitalImageRelations = relations(hospitalImage, ({ one }) => ({
  hospital: one(hospital, { fields: [hospitalImage.hospitalId], references: [hospital.id] }),
  media: one(media, { fields: [hospitalImage.mediaId], references: [media.id] })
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
  notes: many(enquiryNote),
  attachments: many(enquiryAttachment)
}));

export const enquiryAttachmentRelations = relations(enquiryAttachment, ({ one }) => ({
  enquiry: one(enquiry, { fields: [enquiryAttachment.enquiryId], references: [enquiry.id] }),
  media: one(media, { fields: [enquiryAttachment.mediaId], references: [media.id] })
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
  photo: one(media, { fields: [testimonial.photoId], references: [media.id] }),
  treatment: one(treatment, { fields: [testimonial.treatmentId], references: [treatment.id] }),
  hospital: one(hospital, { fields: [testimonial.hospitalId], references: [hospital.id] })
}));

export const blogPostRelations = relations(blogPost, ({ one }) => ({
  coverImage: one(media, { fields: [blogPost.coverImageId], references: [media.id] }),
  speciality: one(speciality, { fields: [blogPost.specialityId], references: [speciality.id] }),
  author: one(user, { fields: [blogPost.authorId], references: [user.id] }),
  reviewedBy: one(doctor, { fields: [blogPost.reviewedById], references: [doctor.id] })
}));

/* ------------------------------------- Media -------------------------------------- */

export const mediaRelations = relations(media, ({ one }) => ({
  uploadedBy: one(user, { fields: [media.uploadedById], references: [user.id] })
}));

/* ------------------------------------- System ------------------------------------- */

export const auditLogRelations = relations(auditLog, ({ one }) => ({
  actor: one(user, { fields: [auditLog.actorId], references: [user.id] })
}));
