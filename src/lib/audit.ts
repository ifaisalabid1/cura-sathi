/** The kinds of record the audit log covers, as stored in `audit_log.entity_type`. */
export const AUDIT_ENTITY_LABELS = {
  enquiry: "Enquiry",
  speciality: "Speciality",
  treatment: "Treatment",
  city: "City",
  hospital: "Hospital",
  doctor: "Doctor",
  blog_post: "Blog post",
  faq: "FAQ",
  testimonial: "Testimonial",
  redirect: "Redirect",
  user: "Staff member",
  media: "Image"
} as const;

export type AuditEntityType = keyof typeof AUDIT_ENTITY_LABELS;

export const AUDIT_ENTITY_TYPES = Object.keys(AUDIT_ENTITY_LABELS) as [
  AuditEntityType,
  ...AuditEntityType[]
];

/** The second half of an action, e.g. `status_change` in `hospital.status_change`. */
const ACTION_LABELS: Record<string, string> = {
  create: "Added",
  update: "Edited",
  status_change: "Changed status",
  delete: "Deleted",
  assign: "Assigned",
  report_download: "Downloaded a report",
  invite: "Invited",
  invite_resend: "Resent the invitation",
  deactivate: "Deactivated",
  reactivate: "Reactivated",
  two_factor_reset: "Reset two-factor"
};

/** "Edited", from `hospital.update`. Unknown actions read as their own words. */
export function auditActionLabel(action: string): string {
  const verb = action.slice(action.indexOf(".") + 1);
  return ACTION_LABELS[verb] ?? verb.replaceAll("_", " ");
}

export function auditEntityLabel(type: string): string {
  return type in AUDIT_ENTITY_LABELS ? AUDIT_ENTITY_LABELS[type as AuditEntityType] : type;
}
