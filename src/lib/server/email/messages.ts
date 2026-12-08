import { caseNumber } from "#lib/enquiry-workflow.ts";
import { renderEmail, type EmailContent } from "./render.ts";
import EnquiryReceived from "./templates/EnquiryReceived.svelte";
import NewEnquiryAlert from "./templates/NewEnquiryAlert.svelte";
import PasswordReset from "./templates/PasswordReset.svelte";
import StaffInvitation from "./templates/StaffInvitation.svelte";

/** Auto-reply to the patient. */
export function enquiryReceivedEmail(props: {
  name: string;
  number: number;
  treatment: string | null;
}): Promise<EmailContent> {
  const number = caseNumber(props.number);

  return renderEmail(
    EnquiryReceived,
    { name: props.name, caseNumber: number, treatment: props.treatment },
    `We have received your enquiry (${number})`
  );
}

/** Alert to the case team. Deliberately excludes the patient's email and phone. */
export function newEnquiryAlertEmail(props: {
  number: number;
  name: string;
  country: string;
  treatment: string | null;
  message: string | null;
  adminUrl: string;
}): Promise<EmailContent> {
  const number = caseNumber(props.number);

  return renderEmail(
    NewEnquiryAlert,
    { ...props, caseNumber: number },
    `New enquiry ${number}: ${props.treatment ?? "General"} (${props.country})`
  );
}

/** Link to choose a new password, sent to a staff member who asked for one. */
export function passwordResetEmail(props: { name: string; url: string }): Promise<EmailContent> {
  return renderEmail(PasswordReset, props, "Reset your Bondhu Care password");
}

/** Link to choose a first password, sent to someone an admin has just invited. */
export function staffInvitationEmail(props: { name: string; url: string }): Promise<EmailContent> {
  return renderEmail(StaffInvitation, props, "You're invited to Bondhu Care");
}
