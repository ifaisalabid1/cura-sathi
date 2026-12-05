import { and, asc, desc, eq, ilike, type SQL } from "drizzle-orm";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import { hospital, testimonial, treatment } from "#lib/server/db/schema/index.ts";
import { containsPattern, PAGE_SIZE, type ListQuery, type Page } from "../shared/listing.ts";

export type Testimonial = typeof testimonial.$inferSelect;
type TestimonialValues = typeof testimonial.$inferInsert;
export type TestimonialListItem = Pick<
  Testimonial,
  "id" | "patientName" | "countryCode" | "status" | "hasConsent" | "featured" | "updatedAt"
> & {
  treatment: string | null;
  hospital: string | null;
};

export async function insertTestimonial(
  values: TestimonialValues,
  executor: Executor = db
): Promise<Testimonial> {
  const [row] = await executor.insert(testimonial).values(values).returning();
  return row;
}

/** Updates a testimonial that exists: lock it with `findTestimonialForUpdate` first. */
export async function updateTestimonialById(
  id: string,
  values: Partial<TestimonialValues>,
  executor: Executor = db
): Promise<Testimonial> {
  const [row] = await executor
    .update(testimonial)
    .set(values)
    .where(eq(testimonial.id, id))
    .returning();
  return row;
}

export async function deleteTestimonialById(id: string, executor: Executor = db): Promise<void> {
  await executor.delete(testimonial).where(eq(testimonial.id, id));
}

export async function findTestimonialById(
  id: string,
  executor: Executor = db
): Promise<Testimonial | undefined> {
  return executor.query.testimonial.findFirst({ where: eq(testimonial.id, id) });
}

export async function findTestimonialForUpdate(
  id: string,
  tx: Transaction
): Promise<Testimonial | undefined> {
  const [row] = await tx.select().from(testimonial).where(eq(testimonial.id, id)).for("update");
  return row;
}

/** Featured first, then in display order. */
export async function listTestimonials(
  { q, status, page }: ListQuery,
  executor: Executor = db
): Promise<Page<TestimonialListItem>> {
  const filters: SQL[] = [];
  if (q) filters.push(ilike(testimonial.patientName, containsPattern(q)));
  if (status) filters.push(eq(testimonial.status, status));
  const where = and(...filters);

  const [items, total] = await Promise.all([
    executor
      .select({
        id: testimonial.id,
        patientName: testimonial.patientName,
        countryCode: testimonial.countryCode,
        status: testimonial.status,
        hasConsent: testimonial.hasConsent,
        featured: testimonial.featured,
        updatedAt: testimonial.updatedAt,
        treatment: treatment.name,
        hospital: hospital.name
      })
      .from(testimonial)
      .leftJoin(treatment, eq(treatment.id, testimonial.treatmentId))
      .leftJoin(hospital, eq(hospital.id, testimonial.hospitalId))
      .where(where)
      .orderBy(desc(testimonial.featured), asc(testimonial.sortOrder), desc(testimonial.createdAt))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(testimonial, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}
