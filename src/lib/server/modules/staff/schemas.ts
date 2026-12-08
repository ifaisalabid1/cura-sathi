import { z } from "zod";
import { STAFF_ROLES } from "#lib/permissions.ts";

const name = z
  .string()
  .trim()
  .min(2, "Enter a name of at least 2 characters.")
  .max(100, "Use at most 100 characters.");

/** New staff get the narrowest role unless an admin picks another. */
const role = z.enum(STAFF_ROLES, "Choose a role.").default("case_manager");

/** Someone an admin adds. They get an email to choose their password. */
export const inviteStaffInput = z.object({
  name,
  email: z
    .string()
    .trim()
    .toLowerCase()
    .max(254, "Use at most 254 characters.")
    .pipe(z.email("Enter a valid email address.")),
  role
});

/** What an admin can change later. The email stays: it's how they sign in. */
export const staffInput = z.object({ name, role });

export type InviteStaffInput = z.output<typeof inviteStaffInput>;
export type StaffInput = z.output<typeof staffInput>;
