import { logger } from "#lib/server/logger.ts";
import { boss } from "./boss.ts";
import {
  PURGE_ORPHANED_DOCUMENTS,
  purgeOrphanedDocumentsSchedule,
  runPurgeOrphanedDocuments
} from "./purge-orphaned-documents.ts";
import { SEND_EMAIL, sendEmail, sendEmailQueue } from "./send-email.ts";

export { queueEmail } from "./send-email.ts";

/** Creates the queues (idempotent), registers workers and schedules. Called once at startup. */
export async function startJobs(): Promise<void> {
  await boss.start();

  await boss.createQueue(SEND_EMAIL, sendEmailQueue);
  await boss.work(SEND_EMAIL, { localConcurrency: 2 }, sendEmail);

  await boss.createQueue(PURGE_ORPHANED_DOCUMENTS);
  await boss.work(PURGE_ORPHANED_DOCUMENTS, runPurgeOrphanedDocuments);
  await boss.schedule(PURGE_ORPHANED_DOCUMENTS, purgeOrphanedDocumentsSchedule.cron, null, {
    tz: purgeOrphanedDocumentsSchedule.tz
  });

  logger.info("background jobs started");
}

/** Lets running jobs finish (up to 20 s), then closes the queue's database connections. */
export async function stopJobs(): Promise<void> {
  await boss.stop({ graceful: true, timeout: 20_000 });
  logger.info("background jobs stopped");
}
