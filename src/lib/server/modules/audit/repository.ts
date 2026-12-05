import { and, eq } from "drizzle-orm";
import { db, type Executor } from "#lib/server/db/index.ts";
import { auditLog } from "#lib/server/db/schema/index.ts";

export type NewAuditLog = typeof auditLog.$inferInsert;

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
