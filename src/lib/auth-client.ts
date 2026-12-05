import { createAuthClient } from "better-auth/svelte";
import { twoFactorClient } from "better-auth/client/plugins";

/**
 * Calls better-auth's `/api/auth/*` endpoints from the browser. Sign-in and 2FA go
 * through here, not `auth.api` on the server, because better-auth only rate-limits
 * requests that reach its HTTP handler.
 */
export const authClient = createAuthClient({
  plugins: [twoFactorClient()]
});

/** Clearer wording for the errors staff are most likely to see. */
const MESSAGES: Record<string, string> = {
  INVALID_CODE: "That code is not correct. Check your authenticator app and try again.",
  INVALID_BACKUP_CODE: "That backup code is not valid, or it has already been used.",
  INVALID_TWO_FACTOR_COOKIE: "This sign-in has expired. Go back and sign in again.",
  INVALID_TOKEN: "This link has expired or has already been used. Ask for a new one."
};

/** A message staff can act on, for an error returned by an `authClient` call. */
export function authErrorMessage(error: {
  status: number;
  code?: string;
  message?: string;
}): string {
  if (error.status === 429) return "Too many attempts. Wait a minute, then try again.";
  return (
    (error.code && MESSAGES[error.code]) ||
    error.message ||
    "Something went wrong. Please try again."
  );
}
