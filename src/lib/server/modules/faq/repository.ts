import { and, asc, desc, eq, ilike, isNull, sql, type Column, type SQL } from "drizzle-orm";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import { faq, hospital, speciality, treatment } from "#lib/server/db/schema/index.ts";
import { containsPattern, PAGE_SIZE, type ListQuery, type Page } from "../shared/listing.ts";

export type Faq = typeof faq.$inferSelect;
type FaqValues = typeof faq.$inferInsert;
/** The page a question belongs to. All `null` means the general FAQ page. */
export type FaqParent = Pick<Faq, "treatmentId" | "hospitalId" | "specialityId">;
export type FaqListItem = Pick<Faq, "id" | "question" | "status" | "sortOrder" | "updatedAt"> & {
  /** Name of the treatment, hospital or speciality; `null` for the general FAQ page. */
  page: string | null;
};

export async function insertFaq(values: FaqValues, executor: Executor = db): Promise<Faq> {
  const [row] = await executor.insert(faq).values(values).returning();
  return row;
}

/** Updates a question that exists: lock it with `findFaqForUpdate` first. */
export async function updateFaqById(
  id: string,
  values: Partial<FaqValues>,
  executor: Executor = db
): Promise<Faq> {
  const [row] = await executor.update(faq).set(values).where(eq(faq.id, id)).returning();
  return row;
}

export async function deleteFaqById(id: string, executor: Executor = db): Promise<void> {
  await executor.delete(faq).where(eq(faq.id, id));
}

export async function findFaqById(id: string, executor: Executor = db): Promise<Faq | undefined> {
  return executor.query.faq.findFirst({ where: eq(faq.id, id) });
}

export async function findFaqForUpdate(id: string, tx: Transaction): Promise<Faq | undefined> {
  const [row] = await tx.select().from(faq).where(eq(faq.id, id)).for("update");
  return row;
}

const matches = (column: Column, value: string | null): SQL =>
  value === null ? isNull(column) : eq(column, value);

/** Every question on one page, in display order. */
export async function listFaqsFor(parent: FaqParent, executor: Executor = db): Promise<Faq[]> {
  return executor
    .select()
    .from(faq)
    .where(
      and(
        matches(faq.treatmentId, parent.treatmentId),
        matches(faq.hospitalId, parent.hospitalId),
        matches(faq.specialityId, parent.specialityId)
      )
    )
    .orderBy(asc(faq.sortOrder), asc(faq.createdAt));
}

export async function listFaqs(
  { q, status, page }: ListQuery,
  executor: Executor = db
): Promise<Page<FaqListItem>> {
  const filters: SQL[] = [];
  if (q) filters.push(ilike(faq.question, containsPattern(q)));
  if (status) filters.push(eq(faq.status, status));
  const where = and(...filters);

  const [items, total] = await Promise.all([
    executor
      .select({
        id: faq.id,
        question: faq.question,
        status: faq.status,
        sortOrder: faq.sortOrder,
        updatedAt: faq.updatedAt,
        page: sql<string | null>`coalesce(${treatment.name}, ${hospital.name}, ${speciality.name})`
      })
      .from(faq)
      .leftJoin(treatment, eq(treatment.id, faq.treatmentId))
      .leftJoin(hospital, eq(hospital.id, faq.hospitalId))
      .leftJoin(speciality, eq(speciality.id, faq.specialityId))
      .where(where)
      .orderBy(desc(faq.updatedAt))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(faq, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}
