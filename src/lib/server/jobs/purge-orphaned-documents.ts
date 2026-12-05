import { purgeOrphanedDocuments } from "#lib/server/modules/media/service.ts";
import { logger } from "#lib/server/logger.ts";

export const PURGE_ORPHANED_DOCUMENTS = "purge-orphaned-documents";

/** Every night at 03:00 India time. */
export const purgeOrphanedDocumentsSchedule = { cron: "0 3 * * *", tz: "Asia/Kolkata" };

export async function runPurgeOrphanedDocuments(): Promise<void> {
  const removed = await purgeOrphanedDocuments();
  if (removed > 0) logger.info({ removed }, "purged orphaned patient documents");
}
