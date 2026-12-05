import type { enquirySource, enquiryStatus } from "#lib/server/db/schema/enums.ts";

export type EnquiryStatus = (typeof enquiryStatus.enumValues)[number];

export type EnquirySource = (typeof enquirySource.enumValues)[number];

export const SOURCE_LABELS: Record<EnquirySource, string> = {
  website: "Website",
  whatsapp: "WhatsApp",
  phone: "Phone",
  email: "Email",
  referral: "Referral"
};

/** A case number as staff and patients see it: `BC-1042`. */
export const caseNumber = (number: number) => `BC-${number}`;

export const STATUS_LABELS: Record<EnquiryStatus, string> = {
  new: "New",
  contacted: "Contacted",
  reports_received: "Reports received",
  opinions_shared: "Opinions shared",
  travel_planned: "Travel planned",
  in_treatment: "In treatment",
  completed: "Completed",
  lost: "Lost",
  spam: "Spam"
};

/**
 * Where a case can go next: forward through the pipeline (skipping a stage when
 * the patient is ahead, e.g. reports sent with the form), to `lost` from any open
 * stage, and back from `lost` or `spam` to reopen it.
 */
export const NEXT_STATUSES: Record<EnquiryStatus, readonly EnquiryStatus[]> = {
  new: ["contacted", "reports_received", "lost", "spam"],
  contacted: ["reports_received", "opinions_shared", "lost"],
  reports_received: ["opinions_shared", "lost"],
  opinions_shared: ["travel_planned", "lost"],
  travel_planned: ["in_treatment", "lost"],
  in_treatment: ["completed"],
  completed: [],
  lost: ["contacted"],
  spam: ["new"]
};

export function canMoveTo(from: EnquiryStatus, to: EnquiryStatus): boolean {
  return NEXT_STATUSES[from].includes(to);
}
