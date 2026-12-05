import { and, asc, eq, ilike, type SQL } from "drizzle-orm";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import { city, hospital } from "#lib/server/db/schema/index.ts";
import { containsPattern, PAGE_SIZE, type ListQuery, type Page } from "../shared/listing.ts";

export type City = typeof city.$inferSelect;
type CityValues = typeof city.$inferInsert;
export type CityListItem = Pick<City, "id" | "name" | "slug" | "state" | "status" | "updatedAt"> & {
  hospitals: number;
};

export async function insertCity(values: CityValues, executor: Executor = db): Promise<City> {
  const [row] = await executor.insert(city).values(values).returning();
  return row;
}

/** Updates a city that exists: lock it with `findCityForUpdate` first. */
export async function updateCityById(
  id: string,
  values: Partial<CityValues>,
  executor: Executor = db
): Promise<City> {
  const [row] = await executor.update(city).set(values).where(eq(city.id, id)).returning();
  return row;
}

export async function deleteCityById(id: string, executor: Executor = db): Promise<void> {
  await executor.delete(city).where(eq(city.id, id));
}

export async function findCityById(id: string, executor: Executor = db): Promise<City | undefined> {
  return executor.query.city.findFirst({ where: eq(city.id, id) });
}

/** Reads a city and locks its row until the transaction ends, so concurrent edits queue up. */
export async function findCityForUpdate(id: string, tx: Transaction): Promise<City | undefined> {
  const [row] = await tx.select().from(city).where(eq(city.id, id)).for("update");
  return row;
}

export async function countPublishedHospitalsIn(
  cityId: string,
  executor: Executor = db
): Promise<number> {
  return executor.$count(
    hospital,
    and(eq(hospital.cityId, cityId), eq(hospital.status, "published"))
  );
}

export async function listCities(
  { q, status, page }: ListQuery,
  executor: Executor = db
): Promise<Page<CityListItem>> {
  const filters: SQL[] = [];
  if (q) filters.push(ilike(city.name, containsPattern(q)));
  if (status) filters.push(eq(city.status, status));
  const where = and(...filters);

  const [items, total] = await Promise.all([
    executor
      .select({
        id: city.id,
        name: city.name,
        slug: city.slug,
        state: city.state,
        status: city.status,
        updatedAt: city.updatedAt,
        hospitals: executor.$count(hospital, eq(hospital.cityId, city.id))
      })
      .from(city)
      .where(where)
      .orderBy(asc(city.name))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(city, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}

export type CityOption = Pick<City, "id" | "name" | "status">;

/** Every city, for select inputs in admin forms. */
export async function listCityOptions(executor: Executor = db): Promise<CityOption[]> {
  return executor
    .select({ id: city.id, name: city.name, status: city.status })
    .from(city)
    .orderBy(asc(city.name));
}

/**
 * Reads a city's status and keeps it from changing until the transaction ends, so it
 * can't be unpublished while a page that depends on it is being published.
 */
export async function findCityStatusForShare(
  id: string,
  tx: Transaction
): Promise<Pick<City, "id" | "name" | "status"> | undefined> {
  const [row] = await tx
    .select({ id: city.id, name: city.name, status: city.status })
    .from(city)
    .where(eq(city.id, id))
    .for("share");
  return row;
}
