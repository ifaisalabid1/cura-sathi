import { and, asc, eq, ilike, type SQL } from "drizzle-orm";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import { speciality, treatment } from "#lib/server/db/schema/index.ts";
import { containsPattern, PAGE_SIZE, type ListQuery, type Page } from "../shared/listing.ts";

export type Treatment = typeof treatment.$inferSelect;
type TreatmentValues = typeof treatment.$inferInsert;
export type TreatmentListItem = Pick<Treatment, "id" | "name" | "slug" | "status" | "updatedAt"> & {
  speciality: string;
};
export type TreatmentOption = Pick<Treatment, "id" | "name" | "status" | "specialityId">;

export async function insertTreatment(
  values: TreatmentValues,
  executor: Executor = db
): Promise<Treatment> {
  const [row] = await executor.insert(treatment).values(values).returning();
  return row;
}

/** Updates a treatment that exists: lock it with `findTreatmentForUpdate` first. */
export async function updateTreatmentById(
  id: string,
  values: Partial<TreatmentValues>,
  executor: Executor = db
): Promise<Treatment> {
  const [row] = await executor
    .update(treatment)
    .set(values)
    .where(eq(treatment.id, id))
    .returning();
  return row;
}

export async function deleteTreatmentById(id: string, executor: Executor = db): Promise<void> {
  await executor.delete(treatment).where(eq(treatment.id, id));
}

export async function findTreatmentById(
  id: string,
  executor: Executor = db
): Promise<Treatment | undefined> {
  return executor.query.treatment.findFirst({ where: eq(treatment.id, id) });
}

export async function findTreatmentForUpdate(
  id: string,
  tx: Transaction
): Promise<Treatment | undefined> {
  const [row] = await tx.select().from(treatment).where(eq(treatment.id, id)).for("update");
  return row;
}

export async function listTreatments(
  { q, status, page }: ListQuery,
  executor: Executor = db
): Promise<Page<TreatmentListItem>> {
  const filters: SQL[] = [];
  if (q) filters.push(ilike(treatment.name, containsPattern(q)));
  if (status) filters.push(eq(treatment.status, status));
  const where = and(...filters);

  const [items, total] = await Promise.all([
    executor
      .select({
        id: treatment.id,
        name: treatment.name,
        slug: treatment.slug,
        status: treatment.status,
        updatedAt: treatment.updatedAt,
        speciality: speciality.name
      })
      .from(treatment)
      .innerJoin(speciality, eq(speciality.id, treatment.specialityId))
      .where(where)
      .orderBy(asc(treatment.name))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(treatment, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}

/** Every treatment, for select inputs in admin forms (grouped by speciality there). */
export async function listTreatmentOptions(executor: Executor = db): Promise<TreatmentOption[]> {
  return executor
    .select({
      id: treatment.id,
      name: treatment.name,
      status: treatment.status,
      specialityId: treatment.specialityId
    })
    .from(treatment)
    .orderBy(asc(treatment.name));
}
