import { and, asc, eq, ilike, type SQL } from "drizzle-orm";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import { doctor, doctorHospital, doctorSpeciality, hospital } from "#lib/server/db/schema/index.ts";
import { containsPattern, PAGE_SIZE, type ListQuery, type Page } from "../shared/listing.ts";

export type Doctor = typeof doctor.$inferSelect;
type DoctorValues = typeof doctor.$inferInsert;
export type DoctorLinks = {
  specialityIds: string[];
  hospitalIds: string[];
  primaryHospitalId: string | null;
};
export type DoctorListItem = Pick<
  Doctor,
  "id" | "name" | "slug" | "status" | "featured" | "updatedAt"
> & { mainHospital: string | null };
export type DoctorOption = Pick<Doctor, "id" | "name" | "status">;

export async function insertDoctor(values: DoctorValues, executor: Executor = db): Promise<Doctor> {
  const [row] = await executor.insert(doctor).values(values).returning();
  return row;
}

/** Updates a doctor that exists: lock it with `findDoctorForUpdate` first. */
export async function updateDoctorById(
  id: string,
  values: Partial<DoctorValues>,
  executor: Executor = db
): Promise<Doctor> {
  const [row] = await executor.update(doctor).set(values).where(eq(doctor.id, id)).returning();
  return row;
}

export async function deleteDoctorById(id: string, executor: Executor = db): Promise<void> {
  await executor.delete(doctor).where(eq(doctor.id, id));
}

export async function findDoctorById(
  id: string,
  executor: Executor = db
): Promise<Doctor | undefined> {
  return executor.query.doctor.findFirst({ where: eq(doctor.id, id) });
}

export async function findDoctorForUpdate(
  id: string,
  tx: Transaction
): Promise<Doctor | undefined> {
  const [row] = await tx.select().from(doctor).where(eq(doctor.id, id)).for("update");
  return row;
}

export async function findDoctorLinks(id: string, executor: Executor = db): Promise<DoctorLinks> {
  const [specialities, hospitals] = await Promise.all([
    executor
      .select({ id: doctorSpeciality.specialityId })
      .from(doctorSpeciality)
      .where(eq(doctorSpeciality.doctorId, id)),
    executor
      .select({ id: doctorHospital.hospitalId, isPrimary: doctorHospital.isPrimary })
      .from(doctorHospital)
      .where(eq(doctorHospital.doctorId, id))
  ]);

  return {
    specialityIds: specialities.map((row) => row.id),
    hospitalIds: hospitals.map((row) => row.id),
    primaryHospitalId: hospitals.find((row) => row.isPrimary)?.id ?? null
  };
}

/** Replaces all of a doctor's specialities and hospitals. */
export async function replaceDoctorLinks(
  doctorId: string,
  links: DoctorLinks,
  tx: Transaction
): Promise<void> {
  await tx.delete(doctorSpeciality).where(eq(doctorSpeciality.doctorId, doctorId));
  await tx.delete(doctorHospital).where(eq(doctorHospital.doctorId, doctorId));

  if (links.specialityIds.length > 0) {
    await tx
      .insert(doctorSpeciality)
      .values(links.specialityIds.map((specialityId) => ({ doctorId, specialityId })));
  }
  if (links.hospitalIds.length > 0) {
    await tx.insert(doctorHospital).values(
      links.hospitalIds.map((hospitalId) => ({
        doctorId,
        hospitalId,
        isPrimary: hospitalId === links.primaryHospitalId
      }))
    );
  }
}

export async function listDoctors(
  { q, status, page }: ListQuery,
  executor: Executor = db
): Promise<Page<DoctorListItem>> {
  const filters: SQL[] = [];
  if (q) filters.push(ilike(doctor.name, containsPattern(q)));
  if (status) filters.push(eq(doctor.status, status));
  const where = and(...filters);

  const [items, total] = await Promise.all([
    executor
      .select({
        id: doctor.id,
        name: doctor.name,
        slug: doctor.slug,
        status: doctor.status,
        featured: doctor.featured,
        updatedAt: doctor.updatedAt,
        mainHospital: hospital.name
      })
      .from(doctor)
      .leftJoin(
        doctorHospital,
        and(eq(doctorHospital.doctorId, doctor.id), eq(doctorHospital.isPrimary, true))
      )
      .leftJoin(hospital, eq(hospital.id, doctorHospital.hospitalId))
      .where(where)
      .orderBy(asc(doctor.name))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(doctor, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}

/** Every doctor, for select inputs in admin forms (e.g. a blog post's medical reviewer). */
export async function listDoctorOptions(executor: Executor = db): Promise<DoctorOption[]> {
  return executor
    .select({ id: doctor.id, name: doctor.name, status: doctor.status })
    .from(doctor)
    .orderBy(asc(doctor.name));
}
