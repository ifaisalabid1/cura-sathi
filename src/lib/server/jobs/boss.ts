import { PgBoss } from "pg-boss";
import { DATABASE_URL } from "$app/env/private";
import { logger } from "#lib/server/logger.ts";

/**
 * Background job queue stored in Postgres (schema `pgboss`), so jobs survive
 * restarts and deploys without running Redis.
 */
export const boss = new PgBoss({
  connectionString: DATABASE_URL,
  application_name: "bondhu-care-jobs",
  schema: "pgboss",
  max: 4
});

boss.on("error", (err) => logger.error({ err }, "pg-boss error"));
