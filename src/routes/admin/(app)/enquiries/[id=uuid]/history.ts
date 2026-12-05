import {
  SOURCE_LABELS,
  STATUS_LABELS,
  type EnquirySource,
  type EnquiryStatus
} from "#lib/enquiry-workflow.ts";
import type { PageData } from "./$types";

type Entry = PageData["history"][number];

/** Names to show for ids that audit entries store. */
export type HistoryContext = {
  staff: Map<string, string>;
  reports: Map<string, string>;
};

/** How fields read in "edited the patient's phone and email". */
const FIELD_LABELS: Record<string, string> = {
  fullName: "name",
  email: "email",
  phone: "phone",
  whatsappAvailable: "WhatsApp",
  countryCode: "country",
  patientAge: "age",
  message: "message",
  treatmentId: "treatment",
  hospitalId: "hospital",
  doctorId: "doctor"
};

function labelFor<K extends string>(labels: Record<K, string>, value: unknown): string {
  return typeof value === "string" && value in labels ? labels[value as K] : "an unknown value";
}

function nameFor(names: Map<string, string>, id: unknown, fallback: string): string {
  return (typeof id === "string" && names.get(id)) || fallback;
}

function list(words: string[]): string {
  return words.length < 2 ? words.join("") : `${words.slice(0, -1).join(", ")} and ${words.at(-1)}`;
}

/** One line of the case history, e.g. "Rafiq Islam changed the status from New to Contacted". */
export function describe(entry: Entry, context: HistoryContext): string {
  const who = entry.actor ?? "A former staff member";
  const changes = entry.changes ?? {};

  switch (entry.action) {
    case "enquiry.create":
      return `${who} logged the enquiry (${labelFor<EnquirySource>(SOURCE_LABELS, changes.source?.to)})`;

    case "enquiry.status_change": {
      const from = labelFor<EnquiryStatus>(STATUS_LABELS, changes.status?.from);
      const to = labelFor<EnquiryStatus>(STATUS_LABELS, changes.status?.to);
      const reason = changes.lostReason?.to;
      return `${who} changed the status from ${from} to ${to}${typeof reason === "string" ? `: ${reason}` : ""}`;
    }

    case "enquiry.assign": {
      const assignee = changes.assignedToId?.to;
      if (assignee === null || assignee === undefined) return `${who} unassigned the case`;

      const name = nameFor(context.staff, assignee, "a former staff member");
      return name === entry.actor ? `${who} took the case` : `${who} assigned the case to ${name}`;
    }

    case "enquiry.update": {
      const fields = Object.keys(changes).map((key) => FIELD_LABELS[key] ?? key);
      return `${who} edited the patient's ${list(fields)}`;
    }

    case "enquiry.report_download":
      return `${who} downloaded ${nameFor(context.reports, changes.report?.to, "a report")}`;

    default:
      return `${who} made a change`;
  }
}
