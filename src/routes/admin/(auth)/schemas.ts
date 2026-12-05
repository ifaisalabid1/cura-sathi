import { z } from "zod";

const email = z
  .string()
  .trim()
  .toLowerCase()
  .max(254)
  .pipe(z.email("Enter a valid email address."));

const password = z.string().min(1, "Enter your password.");

export const loginSchema = z.object({ email, password });

export const confirmPasswordSchema = z.object({ password });

/** A 6-digit code from an authenticator app, or one of the backup codes. */
export const twoFactorCodeSchema = z.object({
  code: z.string().trim().min(1, "Enter the code.")
});
