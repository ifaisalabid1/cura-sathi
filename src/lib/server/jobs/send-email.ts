import type { Job, SendOptions } from "pg-boss";
import { EMAIL_FROM } from "$app/env/private";
import type { EmailContent } from "#lib/server/email/render.ts";
import { mailer } from "#lib/server/email/transport.ts";
import { logger } from "#lib/server/logger.ts";
import { boss } from "./boss.ts";

export const SEND_EMAIL = "send-email";

export type EmailJob = EmailContent & {
  to: string;
  replyTo?: string;
};

export const sendEmailQueue = {
  // SES or the network may be briefly unavailable: retry for ~2 hours with backoff.
  retryLimit: 8,
  retryDelay: 30,
  retryBackoff: true,
  retryDelayMax: 1800,
  expireInSeconds: 60,
  // Jobs hold patient names and messages: keep them only as long as needed.
  deleteAfterSeconds: 60 * 60 * 24 * 3
};

/**
 * Queues an email. It is sent in the background and retried if SMTP fails.
 * `options` override the queue's retry and retention settings for this email.
 */
export async function queueEmail(email: EmailJob, options?: SendOptions): Promise<void> {
  await boss.send(SEND_EMAIL, email, options);
}

export async function sendEmail([job]: Job<EmailJob>[]): Promise<void> {
  const { to, replyTo, subject, html, text } = job.data;

  try {
    const info = await mailer.sendMail({ from: EMAIL_FROM, to, replyTo, subject, html, text });
    logger.info({ jobId: job.id, messageId: info.messageId }, "email sent");
  } catch (err) {
    logger.warn({ err, jobId: job.id, attempt: job.retryCount + 1 }, "email failed; will retry");
    throw err;
  }
}
