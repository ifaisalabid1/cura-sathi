import { db, type Executor } from "#lib/server/db/index.ts";
import { auditLog } from "#lib/server/db/schema/index.ts";

export type NewAuditLog = typeof auditLog.$inferInsert;

export async function insertAuditLog(values: NewAuditLog, executor: Executor = db): Promise<void> {
  await executor.insert(auditLog).values(values);
}
