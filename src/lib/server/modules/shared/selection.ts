import { isMissingReference } from "#lib/server/db/errors.ts";
import { ValidationError } from "#lib/server/errors.ts";

/** Rethrows a write that linked to a record deleted while the form was open, as a message. */
export function rethrowIfMissingReference(err: unknown): void {
  if (isMissingReference(err)) {
    throw new ValidationError(
      "Something you selected no longer exists. Reload the page and try again."
    );
  }
}

/** Ids as a set, so the audit log ignores the order they were picked in. */
export function sortedIds(ids: string[]): string[] {
  return [...ids].sort();
}
