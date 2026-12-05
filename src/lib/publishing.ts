import type { publishStatus } from "#lib/server/db/schema/enums.ts";

export type PublishStatus = (typeof publishStatus.enumValues)[number];

export const PUBLISH_STATUS_LABELS: Record<PublishStatus, string> = {
  draft: "Draft",
  published: "Published",
  archived: "Archived"
};
