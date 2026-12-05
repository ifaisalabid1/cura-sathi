import type { publishStatus } from "#lib/server/db/schema/index.ts";

export type PublishStatus = (typeof publishStatus.enumValues)[number];

/** Values for a status change. `publishedAt` is the first publication date and never changes after. */
export function statusValues(current: { publishedAt: Date | null }, status: PublishStatus) {
  return {
    status,
    publishedAt: current.publishedAt ?? (status === "published" ? new Date() : null)
  };
}
