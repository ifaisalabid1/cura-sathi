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
  LOG_LEVEL: {
    description: "Minimum pino log level. Defaults to `info`.",
    schema: z.enum(["fatal", "error", "warn", "info", "debug", "trace"]).default("info")
  }
});
