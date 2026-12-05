import { drizzle } from "drizzle-orm/node-postgres";
import { Pool } from "pg";
import { building, dev } from "$app/env";
import { DATABASE_URL } from "$app/env/private";
import { logger } from "#lib/server/logger.ts";
import * as schema from "./schema/index.ts";

/** Shared connection pool. Drizzle and the rate limiters use it. */
export const pool = new Pool({
  connectionString: DATABASE_URL,
  application_name: "bondhu-care",
  max: 10,
  idleTimeoutMillis: 30_000,
  connectionTimeoutMillis: 5_000
});

// An idle client can error (e.g. Postgres restarts). Without a listener this crashes the process.
pool.on("error", (err) => logger.error({ err }, "idle postgres client error"));

if (!dev && !building) {
  // adapter-bun emits this after it stops accepting requests and in-flight ones finish.
  process.once("sveltekit:shutdown", () => {
    void pool.end().then(() => logger.info("postgres pool closed"));
  });
}

export const db = drizzle({ client: pool, schema, casing: "snake_case" });

export type Database = typeof db;

/** A transaction handle, as passed to `db.transaction(async (tx) => …)`. */
export type Transaction = Parameters<Parameters<Database["transaction"]>[0]>[0];

/** Repositories accept either, so callers can run them inside a transaction. */
export type Executor = Database | Transaction;
