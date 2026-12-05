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
  LOG_LEVEL: {
    description: "Minimum pino log level. Defaults to `info`.",
    schema: z.enum(["fatal", "error", "warn", "info", "debug", "trace"]).default("info")
  }
});
