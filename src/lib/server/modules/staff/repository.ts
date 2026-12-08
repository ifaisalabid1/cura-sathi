import { and, asc, eq, exists, ilike, or } from "drizzle-orm";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import { account, session, twoFactor, user } from "#lib/server/db/schema/index.ts";
import { containsPattern, PAGE_SIZE, type Page } from "../shared/listing.ts";

export type StaffUser = typeof user.$inferSelect;
type StaffValues = Partial<typeof user.$inferInsert>;

export type StaffAccount = Pick<
  StaffUser,
  "id" | "name" | "email" | "role" | "banned" | "twoFactorEnabled" | "createdAt" | "updatedAt"
> & {
  /** `false` until an invited person chooses their password. */
  hasPassword: boolean;
};

/** Passwords live on the `credential` account better-auth adds once one is chosen. */
const passwordOf = (userId: typeof user.id | string) =>
  and(eq(account.userId, userId), eq(account.providerId, "credential"));

const columns = {
  id: user.id,
  name: user.name,
  email: user.email,
  role: user.role,
  banned: user.banned,
  twoFactorEnabled: user.twoFactorEnabled,
  createdAt: user.createdAt,
  updatedAt: user.updatedAt,
  hasPassword: exists(
    db.select({ id: account.id }).from(account).where(passwordOf(user.id))
  ).mapWith(Boolean)
};

export async function hasPassword(userId: string, executor: Executor = db): Promise<boolean> {
  return (await executor.$count(account, passwordOf(userId))) > 0;
}

/** By name. The search matches the name or email. */
export async function listStaff(
  { q, page }: { q: string; page: number },
  executor: Executor = db
): Promise<Page<StaffAccount>> {
  const pattern = containsPattern(q);
  const where = q ? or(ilike(user.name, pattern), ilike(user.email, pattern)) : undefined;

  const [items, total] = await Promise.all([
    executor
      .select(columns)
      .from(user)
      .where(where)
      .orderBy(asc(user.name), asc(user.email))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(user, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}

export async function findStaffAccount(
  id: string,
  executor: Executor = db
): Promise<StaffAccount | undefined> {
  const [row] = await executor.select(columns).from(user).where(eq(user.id, id));
  return row;
}

export async function findStaffForUpdate(
  id: string,
  tx: Transaction
): Promise<StaffUser | undefined> {
  const [row] = await tx.select().from(user).where(eq(user.id, id)).for("update");
  return row;
}

/** Updates an account that exists: lock it with `findStaffForUpdate` first. */
export async function updateStaffById(
  id: string,
  values: StaffValues,
  executor: Executor = db
): Promise<StaffUser> {
  const [row] = await executor.update(user).set(values).where(eq(user.id, id)).returning();
  return row;
}

/** Signs them out everywhere. */
export async function deleteSessionsOf(userId: string, executor: Executor = db): Promise<void> {
  await executor.delete(session).where(eq(session.userId, userId));
}

/** Forgets their authenticator secret and backup codes. */
export async function deleteTwoFactorOf(userId: string, executor: Executor = db): Promise<void> {
  await executor.delete(twoFactor).where(eq(twoFactor.userId, userId));
}
