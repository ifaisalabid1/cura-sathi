import { resolve } from "$app/paths";
import type { ResolvedPathname } from "$app/types";

/** The admin page of a record in the audit log, if it has one. */
export function recordHref(type: string, id: string): ResolvedPathname | undefined {
  switch (type) {
    case "enquiry":
      return resolve("/admin/(app)/enquiries/[id=uuid]", { id });
    case "speciality":
      return resolve("/admin/(app)/specialities/[id=uuid]", { id });
    case "treatment":
      return resolve("/admin/(app)/treatments/[id=uuid]", { id });
    case "city":
      return resolve("/admin/(app)/cities/[id=uuid]", { id });
    case "hospital":
      return resolve("/admin/(app)/hospitals/[id=uuid]", { id });
    case "doctor":
      return resolve("/admin/(app)/doctors/[id=uuid]", { id });
    case "blog_post":
      return resolve("/admin/(app)/blog/[id=uuid]", { id });
    case "faq":
      return resolve("/admin/(app)/faqs/[id=uuid]", { id });
    case "testimonial":
      return resolve("/admin/(app)/testimonials/[id=uuid]", { id });
    case "redirect":
      return resolve("/admin/(app)/redirects/[id=uuid]", { id });
    case "user":
      return resolve("/admin/(app)/staff/[id]", { id });
    default:
      return undefined;
  }
}

/** A recorded value, short enough for a table cell. */
export function formatValue(value: unknown): string {
  if (value === null || value === undefined || value === "") return "(empty)";
  if (typeof value === "boolean") return value ? "Yes" : "No";
  if (Array.isArray(value)) return value.length > 0 ? value.map(formatValue).join(", ") : "(none)";

  const text = typeof value === "string" ? value : JSON.stringify(value);
  return text.length > 120 ? `${text.slice(0, 120)}…` : text;
}
