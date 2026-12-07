import type { publishStatus } from "#lib/server/db/schema/enums.ts";

export type PublishStatus = (typeof publishStatus.enumValues)[number];

export const PUBLISH_STATUS_LABELS: Record<PublishStatus, string> = {
  draft: "Draft",
  published: "Published",
  archived: "Archived"
};

export type SelectOption = {
  value: string;
  label: string;
  /** A heading to list the option under, e.g. a treatment's speciality. */
  group?: string;
};

/** Records as choices for a select. Ones that aren't on the website say so. */
export function toSelectOptions(
  records: { id: string; name: string; status: PublishStatus; group?: string }[]
): SelectOption[] {
  return records.map(({ id, name, status, group }) => ({
    value: id,
    label: status === "published" ? name : `${name} (not published)`,
    group
  }));
}
