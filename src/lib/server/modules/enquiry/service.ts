import { ORIGIN, STAFF_INBOX } from "$app/env/private";
import { db } from "#lib/server/db/index.ts";
import type { EnquiryAttribution } from "#lib/server/db/schema/index.ts";
import { enquiryReceivedEmail, newEnquiryAlertEmail } from "#lib/server/email/messages.ts";
import { ValidationError } from "#lib/server/errors.ts";
import { ADMIN_ENQUIRIES } from "#lib/admin-paths.ts";
import { queueEmail } from "#lib/server/jobs/index.ts";
import { logger } from "#lib/server/logger.ts";
import { enquiryLimiter, withinLimit } from "#lib/server/rate-limit.ts";
import { verifyTurnstile } from "#lib/server/turnstile.ts";
import { uploadDocument } from "../media/service.ts";
import { countryName } from "#lib/format.ts";
import { toE164 } from "./phone.ts";
import {
  findPublishedContext,
  insertAttachments,
  insertEnquiry,
  type Enquiry
} from "./repository.ts";
import type { EnquiryInput } from "./schemas.ts";

/** Medical reports a patient can attach to one enquiry. */
export const MAX_REPORTS = 5;

/** What the server knows about the request, besides the form fields. */
export type EnquiryRequest = {
  ip: string | null;
  userAgent: string | null;
  turnstileToken: string;
};

function attributionFrom(input: EnquiryInput): EnquiryAttribution | null {
  const attribution: EnquiryAttribution = {};
  if (input.landingPage) attribution.landingPage = input.landingPage;
  if (input.referrer) attribution.referrer = input.referrer;
  if (input.utmSource) attribution.utmSource = input.utmSource;
  if (input.utmMedium) attribution.utmMedium = input.utmMedium;
  if (input.utmCampaign) attribution.utmCampaign = input.utmCampaign;

  return Object.keys(attribution).length > 0 ? attribution : null;
}

/**
 * Queues the patient's auto-reply and the case team's alert. The enquiry is
 * already saved, so a failure here is logged rather than shown to the patient.
 */
async function notifyNewEnquiry(saved: Enquiry, treatment: string | null): Promise<void> {
  try {
    const [autoReply, alert] = await Promise.all([
      enquiryReceivedEmail({ name: saved.fullName, number: saved.number, treatment }),
      newEnquiryAlertEmail({
        number: saved.number,
        name: saved.fullName,
        country: countryName(saved.countryCode),
        treatment,
        message: saved.message,
        adminUrl: `${ORIGIN}${ADMIN_ENQUIRIES}/${saved.id}`
      })
    ]);

    // Replies from the patient (often with reports attached) go to the case team.
    if (saved.email) await queueEmail({ ...autoReply, to: saved.email, replyTo: STAFF_INBOX });
    await queueEmail({ ...alert, to: STAFF_INBOX });
  } catch (err) {
    logger.error({ err, enquiryId: saved.id }, "could not queue enquiry emails");
  }
}

/**
 * Saves an enquiry from the public form: checks the rate limit and Turnstile,
 * stores the attached reports privately, records the enquiry and queues the emails.
 * Returns the case number shown to the patient.
 */
export async function submitEnquiry(
  input: EnquiryInput,
  reports: File[],
  request: EnquiryRequest
): Promise<{ number: number }> {
  if (!(await withinLimit(enquiryLimiter, request.ip ?? "unknown"))) {
    throw new ValidationError(
      "We have received several enquiries from your network. Please try again in an hour, or message us on WhatsApp."
    );
  }
  if (!(await verifyTurnstile(request.turnstileToken, request.ip))) {
    throw new ValidationError("Please complete the security check and send the form again.");
  }

  // A file input with nothing chosen still sends an empty file.
  const files = reports.filter((file) => file.size > 0);
  if (files.length > MAX_REPORTS) {
    throw new ValidationError(`Attach up to ${MAX_REPORTS} files.`, "reports");
  }

  const phone = toE164(input.phone, input.countryCode);
  if (!phone) throw new ValidationError("Enter a valid phone number.", "phone");

  const context = await findPublishedContext(input);

  // Uploaded first, so a bad file fails before anything is saved. Files left behind by
  // a later failure are removed by the nightly orphaned-document purge.
  const documentIds: string[] = [];
  try {
    for (const file of files) {
      documentIds.push((await uploadDocument(file, { uploadedById: null })).id);
    }
  } catch (err) {
    // Show file problems (wrong type, too large) next to the file input.
    if (err instanceof ValidationError) throw new ValidationError(err.message, "reports");
    throw err;
  }

  const saved = await db.transaction(async (tx) => {
    const created = await insertEnquiry(
      {
        fullName: input.fullName,
        email: input.email,
        phone,
        whatsappAvailable: input.whatsappAvailable,
        countryCode: input.countryCode,
        patientAge: input.patientAge,
        message: input.message,
        // Ignore ids of pages that are not (or no longer) published.
        treatmentId: context.treatment ? input.treatmentId : null,
        hospitalId: context.hospital ? input.hospitalId : null,
        doctorId: context.doctor ? input.doctorId : null,
        attribution: attributionFrom(input),
        consentAt: new Date(),
        ipAddress: request.ip,
        userAgent: request.userAgent?.slice(0, 500) ?? null
      },
      tx
    );
    await insertAttachments(created.id, documentIds, tx);

    return created;
  });

  logger.info(
    { enquiryId: saved.id, number: saved.number, reports: documentIds.length },
    "enquiry received"
  );
  await notifyNewEnquiry(saved, context.treatment);

  return { number: saved.number };
}
