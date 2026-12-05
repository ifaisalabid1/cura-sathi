import { pgEnum } from "drizzle-orm/pg-core";

export const publishStatus = pgEnum("publish_status", ["draft", "published", "archived"]);

/** Where a lead came from. Staff can also log leads received by phone, email or WhatsApp. */
export const enquirySource = pgEnum("enquiry_source", [
  "website",
  "whatsapp",
  "phone",
  "email",
  "referral"
]);

/** The case pipeline, from first contact to treatment. */
export const enquiryStatus = pgEnum("enquiry_status", [
  "new",
  "contacted",
  "reports_received",
  "opinions_shared",
  "travel_planned",
  "in_treatment",
  "completed",
  "lost",
  "spam"
]);

/** Which bucket a file lives in. */
export const mediaVisibility = pgEnum("media_visibility", ["public", "private"]);
