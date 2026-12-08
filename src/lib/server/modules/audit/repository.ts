import { and, desc, eq } from "drizzle-orm";
import type { AuditEntityType } from "#lib/audit.ts";
import { db, type Executor } from "#lib/server/db/index.ts";
import { auditLog, user } from "#lib/server/db/schema/index.ts";
import { PAGE_SIZE, type Page } from "../shared/listing.ts";

export type NewAuditLog = typeof auditLog.$inferInsert;
export type AuditLogItem = Pick<
  typeof auditLog.$inferSelect,
  "id" | "action" | "entityType" | "entityId" | "changes" | "createdAt"
> & {
  /** `null` once the staff member's account is deleted. */
  actor: string | null;
};

export async function insertAuditLog(values: NewAuditLog, executor: Executor = db): Promise<void> {
  await executor.insert(auditLog).values(values);
}

/** Blanks the recorded values of a record's entries, keeping who did what and when. */
export async function clearAuditChanges(
  entityType: string,
  entityId: string,
  executor: Executor = db
): Promise<void> {
  await executor
    .update(auditLog)
    .set({ changes: null })
    .where(and(eq(auditLog.entityType, entityType), eq(auditLog.entityId, entityId)));
}

/** Newest first, optionally for one kind of record. */
export async function listAuditLog(
  { type, page }: { type?: AuditEntityType; page: number },
  executor: Executor = db
): Promise<Page<AuditLogItem>> {
  const where = type ? eq(auditLog.entityType, type) : undefined;

  const [items, total] = await Promise.all([
    executor
      .select({
        id: auditLog.id,
        action: auditLog.action,
        entityType: auditLog.entityType,
        entityId: auditLog.entityId,
        changes: auditLog.changes,
        createdAt: auditLog.createdAt,
        actor: user.name
      })
      .from(auditLog)
      .leftJoin(user, eq(user.id, auditLog.actorId))
      .where(where)
      .orderBy(desc(auditLog.createdAt))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(auditLog, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}
