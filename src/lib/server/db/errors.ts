import { DatabaseError } from "pg";

/** Postgres error codes we handle: https://www.postgresql.org/docs/current/errcodes-appendix.html */
export const PgError = {
  /** A row is still referenced by an `on delete restrict` foreign key. */
  RestrictViolation: "23001",
  /** A row is still referenced by a `no action` foreign key, or a reference points nowhere. */
  ForeignKeyViolation: "23503",
  UniqueViolation: "23505",
  CheckViolation: "23514"
} as const;

/** The Postgres error behind a failed query. Drizzle wraps it in `cause`. */
export function postgresError(err: unknown): DatabaseError | undefined {
  if (err instanceof DatabaseError) return err;
  if (err instanceof Error && err.cause instanceof DatabaseError) return err.cause;
  return undefined;
}

/** Whether a delete failed because other rows still reference the row. */
export function isStillReferenced(err: unknown): boolean {
  const code = postgresError(err)?.code;
  return code === PgError.RestrictViolation || code === PgError.ForeignKeyViolation;
}

/** Whether a write hit the given unique constraint, e.g. `city_slug_unique`. */
export function isUniqueViolation(err: unknown, constraint: string): boolean {
  const cause = postgresError(err);
  return cause?.code === PgError.UniqueViolation && cause.constraint === constraint;
}

/** Whether a write referenced a row that does not exist (e.g. it was deleted meanwhile). */
export function isMissingReference(err: unknown): boolean {
  return postgresError(err)?.code === PgError.ForeignKeyViolation;
}
