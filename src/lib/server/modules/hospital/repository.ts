import { and, asc, count, eq, ilike, type SQL } from "drizzle-orm";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import {
  city,
  doctor,
  doctorHospital,
  hospital,
  hospitalImage,
  hospitalSpeciality,
  hospitalTreatment
} from "#lib/server/db/schema/index.ts";
import { containsPattern, PAGE_SIZE, type ListQuery, type Page } from "../shared/listing.ts";

export type Hospital = typeof hospital.$inferSelect;
type HospitalValues = typeof hospital.$inferInsert;
export type HospitalLinks = {
  specialityIds: string[];
  treatmentIds: string[];
  /** In display order. */
  galleryImageIds: string[];
};
export type HospitalListItem = Pick<
  Hospital,
  "id" | "name" | "slug" | "status" | "featured" | "updatedAt"
> & { city: string };
export type HospitalOption = Pick<Hospital, "id" | "name" | "status"> & { city: string };

export async function insertHospital(
  values: HospitalValues,
  executor: Executor = db
): Promise<Hospital> {
  const [row] = await executor.insert(hospital).values(values).returning();
  return row;
}

/** Updates a hospital that exists: lock it with `findHospitalForUpdate` first. */
export async function updateHospitalById(
  id: string,
  values: Partial<HospitalValues>,
  executor: Executor = db
): Promise<Hospital> {
  const [row] = await executor.update(hospital).set(values).where(eq(hospital.id, id)).returning();
  return row;
}

export async function deleteHospitalById(id: string, executor: Executor = db): Promise<void> {
  await executor.delete(hospital).where(eq(hospital.id, id));
}

export async function findHospitalById(
  id: string,
  executor: Executor = db
): Promise<Hospital | undefined> {
  return executor.query.hospital.findFirst({ where: eq(hospital.id, id) });
}

export async function findHospitalForUpdate(
  id: string,
  tx: Transaction
): Promise<Hospital | undefined> {
  const [row] = await tx.select().from(hospital).where(eq(hospital.id, id)).for("update");
  return row;
}

/** Reads a hospital's status and keeps it from changing until the transaction ends. */
export async function findHospitalStatusForShare(
  id: string,
  tx: Transaction
): Promise<Pick<Hospital, "id" | "name" | "status"> | undefined> {
  const [row] = await tx
    .select({ id: hospital.id, name: hospital.name, status: hospital.status })
    .from(hospital)
    .where(eq(hospital.id, id))
    .for("share");
  return row;
}

export async function findHospitalLinks(
  id: string,
  executor: Executor = db
): Promise<HospitalLinks> {
  const [specialities, treatments, gallery] = await Promise.all([
    executor
      .select({ id: hospitalSpeciality.specialityId })
      .from(hospitalSpeciality)
      .where(eq(hospitalSpeciality.hospitalId, id)),
    executor
      .select({ id: hospitalTreatment.treatmentId })
      .from(hospitalTreatment)
      .where(eq(hospitalTreatment.hospitalId, id)),
    executor
      .select({ id: hospitalImage.mediaId })
      .from(hospitalImage)
      .where(eq(hospitalImage.hospitalId, id))
      .orderBy(asc(hospitalImage.sortOrder))
  ]);

  return {
    specialityIds: specialities.map((row) => row.id),
    treatmentIds: treatments.map((row) => row.id),
    galleryImageIds: gallery.map((row) => row.id)
  };
}

/** Replaces all of a hospital's specialities, treatments and gallery images. */
export async function replaceHospitalLinks(
  hospitalId: string,
  links: HospitalLinks,
  tx: Transaction
): Promise<void> {
  await tx.delete(hospitalSpeciality).where(eq(hospitalSpeciality.hospitalId, hospitalId));
  await tx.delete(hospitalTreatment).where(eq(hospitalTreatment.hospitalId, hospitalId));
  await tx.delete(hospitalImage).where(eq(hospitalImage.hospitalId, hospitalId));

  if (links.specialityIds.length > 0) {
    await tx
      .insert(hospitalSpeciality)
      .values(links.specialityIds.map((specialityId) => ({ hospitalId, specialityId })));
  }
  if (links.treatmentIds.length > 0) {
    await tx
      .insert(hospitalTreatment)
      .values(links.treatmentIds.map((treatmentId) => ({ hospitalId, treatmentId })));
  }
  if (links.galleryImageIds.length > 0) {
    await tx
      .insert(hospitalImage)
      .values(
        links.galleryImageIds.map((mediaId, sortOrder) => ({ hospitalId, mediaId, sortOrder }))
      );
  }
}

/** Published doctors whose main hospital this is. */
export async function countPublishedDoctorsBasedAt(
  hospitalId: string,
  executor: Executor = db
): Promise<number> {
  const [{ total }] = await executor
    .select({ total: count() })
    .from(doctorHospital)
    .innerJoin(doctor, eq(doctor.id, doctorHospital.doctorId))
    .where(
      and(
        eq(doctorHospital.hospitalId, hospitalId),
        eq(doctorHospital.isPrimary, true),
        eq(doctor.status, "published")
      )
    );
  return total;
}

export async function listHospitals(
  { q, status, page }: ListQuery,
  executor: Executor = db
): Promise<Page<HospitalListItem>> {
  const filters: SQL[] = [];
  if (q) filters.push(ilike(hospital.name, containsPattern(q)));
  if (status) filters.push(eq(hospital.status, status));
  const where = and(...filters);

  const [items, total] = await Promise.all([
    executor
      .select({
        id: hospital.id,
        name: hospital.name,
        slug: hospital.slug,
        status: hospital.status,
        featured: hospital.featured,
        updatedAt: hospital.updatedAt,
        city: city.name
      })
      .from(hospital)
      .innerJoin(city, eq(city.id, hospital.cityId))
      .where(where)
      .orderBy(asc(hospital.name))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(hospital, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}

/** Every hospital with its city, for select inputs in admin forms. */
export async function listHospitalOptions(executor: Executor = db): Promise<HospitalOption[]> {
  return executor
    .select({ id: hospital.id, name: hospital.name, status: hospital.status, city: city.name })
    .from(hospital)
    .innerJoin(city, eq(city.id, hospital.cityId))
    .orderBy(asc(hospital.name));
}
