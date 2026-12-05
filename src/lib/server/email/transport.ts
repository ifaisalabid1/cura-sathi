import { createTransport } from "nodemailer";
import { SMTP_HOST, SMTP_PASSWORD, SMTP_PORT, SMTP_USER } from "$app/env/private";

const auth = SMTP_USER ? { user: SMTP_USER, pass: SMTP_PASSWORD } : undefined;

/**
 * Pooled SMTP connection to Amazon SES (Mailpit in development).
 * Port 465 uses implicit TLS. On other ports, STARTTLS is required whenever we
 * log in, so credentials are never sent in plain text. Mailpit has no login.
 */
export const mailer = createTransport({
  host: SMTP_HOST,
  port: SMTP_PORT,
  secure: SMTP_PORT === 465,
  requireTLS: auth !== undefined && SMTP_PORT !== 465,
  auth,
  pool: true,
  maxConnections: 3,
  // SES allows 14 emails/second by default.
  rateLimit: 10
});
