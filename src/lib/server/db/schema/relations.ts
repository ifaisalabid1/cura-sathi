import { relations } from "drizzle-orm";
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

export const cityRelations = relations(city, ({ many }) => ({
  hospitals: many(hospital)
}));

export const specialityRelations = relations(speciality, ({ many }) => ({
  treatments: many(treatment),
  hospitals: many(hospitalSpeciality),
  doctors: many(doctorSpeciality)
}));

export const treatmentRelations = relations(treatment, ({ one, many }) => ({
  speciality: one(speciality, { fields: [treatment.specialityId], references: [speciality.id] }),
  hospitals: many(hospitalTreatment)
}));

export const hospitalRelations = relations(hospital, ({ one, many }) => ({
  city: one(city, { fields: [hospital.cityId], references: [city.id] }),
  specialities: many(hospitalSpeciality),
  treatments: many(hospitalTreatment),
  doctors: many(doctorHospital)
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
