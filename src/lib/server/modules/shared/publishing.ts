import type { publishStatus } from "#lib/server/db/schema/index.ts";
import { ValidationError } from "#lib/server/errors.ts";

export type PublishStatus = (typeof publishStatus.enumValues)[number];

/** Values for a status change. `publishedAt` is the first publication date and never changes after. */
export function statusValues(current: { publishedAt: Date | null }, status: PublishStatus) {
  return {
    status,
    publishedAt: current.publishedAt ?? (status === "published" ? new Date() : null)
  };
}

/**
 * A live page must not depend on one that isn't: its breadcrumbs and links would lead to a 404.
 * `kind` names the parent in the message, e.g. "speciality".
 */
export function assertPublishedParent(
  parent: { name: string; status: PublishStatus },
  kind: string,
  field: string
): void {
  if (parent.status !== "published") {
    throw new ValidationError(
      `The ${kind} "${parent.name}" isn't published. Publish it first.`,
      field
    );
  }
}
