import { defineEnvVars } from "@sveltejs/kit/env";
import { building } from "$app/env";
import { z } from "zod";

/**
 * Required at runtime, but not while `vite build` analyses the app,
 * so the production image can be built without secrets.
 */
function required(schema: z.ZodType<string>) {
  return (value: string | undefined): string => {
    if (building) return value ?? "";

    const result = schema.safeParse(value);
    if (!result.success) throw new Error(z.prettifyError(result.error));

    return result.data;
  };
}

export const variables = defineEnvVars({
  DATABASE_URL: {
    description: "PostgreSQL connection string, e.g. `postgres://user:pass@localhost:5432/db`.",
    schema: required(z.url({ protocol: /^postgres(ql)?$/ }))
  },
  ORIGIN: {
    description: "Public origin of the app, e.g. `https://bondhucare.com`. No trailing slash.",
    schema: required(z.url({ protocol: /^https?$/ }).transform((url) => url.replace(/\/$/, "")))
  },
  BETTER_AUTH_SECRET: {
    description: "Secret used by better-auth to sign tokens. At least 32 random characters.",
    schema: required(z.string().min(32))
  },
  R2_ENDPOINT: {
    description: "R2 S3 API endpoint: `https://<ACCOUNT_ID>.r2.cloudflarestorage.com`.",
    schema: required(z.url({ protocol: /^https?$/ }))
  },
  R2_ACCESS_KEY_ID: {
    description: "R2 API token access key id (Object Read & Write on both buckets).",
    schema: required(z.string().min(1))
  },
  R2_SECRET_ACCESS_KEY: {
    description: "R2 API token secret access key.",
    schema: required(z.string().min(1))
  },
  R2_PUBLIC_BUCKET: {
    description: "Bucket for public images, served through `PUBLIC_MEDIA_ORIGIN`.",
    schema: required(z.string().min(3))
  },
  R2_PRIVATE_BUCKET: {
    description:
      "Bucket for patient documents. Never public; read through short-lived signed URLs.",
    schema: required(z.string().min(3))
  },
  PUBLIC_MEDIA_ORIGIN: {
    description: "Custom domain of the public bucket, e.g. `https://media.bondhucare.com`.",
    public: true,
    static: true,
    schema: required(z.url({ protocol: /^https?$/ }).transform((url) => url.replace(/\/$/, "")))
  },
  PUBLIC_MEDIA_RESIZING: {
    description:
      "`true` once `PUBLIC_MEDIA_ORIGIN` is a custom domain on Cloudflare with image transformations on. An `r2.dev` address can't resize, so until then images are served as uploaded. Defaults to `false`.",
    public: true,
    static: true,
    schema: z.stringbool().default(false)
  },
  SMTP_HOST: {
    description:
      "SMTP server. Amazon SES: `email-smtp.ap-south-1.amazonaws.com`. Dev: `localhost` (Mailpit).",
    schema: required(z.string().min(1))
  },
  SMTP_PORT: {
    description: "587 (STARTTLS) for SES, 1025 for Mailpit. Defaults to 587.",
    schema: z.coerce.number<string | undefined>().int().positive().default(587)
  },
  SMTP_USER: {
    description: "SMTP username (SES SMTP credentials). Leave empty for Mailpit.",
    schema: z.string().optional()
  },
  SMTP_PASSWORD: {
    description: "SMTP password (SES SMTP credentials). Leave empty for Mailpit.",
    schema: z.string().optional()
  },
  EMAIL_FROM: {
    description:
      "Sender shown to recipients, e.g. `Bondhu Care <care@bondhucare.com>`. Must be a verified SES identity.",
    schema: required(z.string().min(3))
  },
  STAFF_INBOX: {
    description: "Where new-enquiry alerts are sent, e.g. `cases@bondhucare.com`.",
    schema: required(z.email())
  },
  TURNSTILE_SECRET_KEY: {
    description:
      "Turnstile widget secret. Dev/test: `1x0000000000000000000000000000000AA` (always passes).",
    schema: required(z.string().min(1))
  },
  LOG_LEVEL: {
    description: "Minimum pino log level. Defaults to `info`.",
    schema: z.enum(["fatal", "error", "warn", "info", "debug", "trace"]).default("info")
  }
});
