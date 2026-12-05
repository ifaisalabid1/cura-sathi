import { z } from "zod";
import { PASSWORD_MAX_LENGTH, PASSWORD_MIN_LENGTH } from "#lib/password-policy.ts";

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

export const requestPasswordResetSchema = z.object({ email });

export const newPasswordSchema = z
  .object({
    password: z
      .string()
      .min(PASSWORD_MIN_LENGTH, `Use at least ${PASSWORD_MIN_LENGTH} characters.`)
      .max(PASSWORD_MAX_LENGTH, `Use at most ${PASSWORD_MAX_LENGTH} characters.`),
    confirmPassword: z.string()
  })
  .refine((values) => values.password === values.confirmPassword, {
    message: "The passwords don't match.",
    path: ["confirmPassword"]
  });
