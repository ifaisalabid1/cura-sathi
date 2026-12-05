import { and, asc, eq, ilike, type SQL } from "drizzle-orm";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import { speciality, treatment } from "#lib/server/db/schema/index.ts";
import { containsPattern, PAGE_SIZE, type ListQuery, type Page } from "../shared/listing.ts";

export type Speciality = typeof speciality.$inferSelect;
type SpecialityValues = typeof speciality.$inferInsert;
export type SpecialityListItem = Pick<
  Speciality,
  "id" | "name" | "slug" | "status" | "sortOrder" | "updatedAt"
> & { treatments: number };

export async function insertSpeciality(
  values: SpecialityValues,
  executor: Executor = db
): Promise<Speciality> {
  const [row] = await executor.insert(speciality).values(values).returning();
  return row;
}

/** Updates a speciality that exists: lock it with `findSpecialityForUpdate` first. */
export async function updateSpecialityById(
  id: string,
  values: Partial<SpecialityValues>,
  executor: Executor = db
): Promise<Speciality> {
  const [row] = await executor
    .update(speciality)
    .set(values)
    .where(eq(speciality.id, id))
    .returning();
  return row;
}

export async function deleteSpecialityById(id: string, executor: Executor = db): Promise<void> {
  await executor.delete(speciality).where(eq(speciality.id, id));
}

export async function findSpecialityById(
  id: string,
  executor: Executor = db
): Promise<Speciality | undefined> {
  return executor.query.speciality.findFirst({ where: eq(speciality.id, id) });
}

export async function findSpecialityForUpdate(
  id: string,
  tx: Transaction
): Promise<Speciality | undefined> {
  const [row] = await tx.select().from(speciality).where(eq(speciality.id, id)).for("update");
  return row;
}

export async function countPublishedTreatmentsIn(
  specialityId: string,
  executor: Executor = db
): Promise<number> {
  return executor.$count(
    treatment,
    and(eq(treatment.specialityId, specialityId), eq(treatment.status, "published"))
  );
}

export async function listSpecialities(
  { q, status, page }: ListQuery,
  executor: Executor = db
): Promise<Page<SpecialityListItem>> {
  const filters: SQL[] = [];
  if (q) filters.push(ilike(speciality.name, containsPattern(q)));
  if (status) filters.push(eq(speciality.status, status));
  const where = and(...filters);

  const [items, total] = await Promise.all([
    executor
      .select({
        id: speciality.id,
        name: speciality.name,
        slug: speciality.slug,
        status: speciality.status,
        sortOrder: speciality.sortOrder,
        updatedAt: speciality.updatedAt,
        treatments: executor.$count(treatment, eq(treatment.specialityId, speciality.id))
      })
      .from(speciality)
      .where(where)
      .orderBy(asc(speciality.sortOrder), asc(speciality.name))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(speciality, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}

export type SpecialityOption = Pick<Speciality, "id" | "name" | "status">;

/** Every speciality, for select inputs in admin forms. */
export async function listSpecialityOptions(executor: Executor = db): Promise<SpecialityOption[]> {
  return executor
    .select({ id: speciality.id, name: speciality.name, status: speciality.status })
    .from(speciality)
    .orderBy(asc(speciality.sortOrder), asc(speciality.name));
}

/**
 * Reads a speciality's status and keeps it from changing until the transaction ends, so it
 * can't be unpublished while a page that depends on it is being published.
 */
export async function findSpecialityStatusForShare(
  id: string,
  tx: Transaction
): Promise<Pick<Speciality, "id" | "name" | "status"> | undefined> {
  const [row] = await tx
    .select({ id: speciality.id, name: speciality.name, status: speciality.status })
    .from(speciality)
    .where(eq(speciality.id, id))
    .for("share");
  return row;
}
