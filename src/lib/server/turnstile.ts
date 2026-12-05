import { TURNSTILE_SECRET_KEY } from "$app/env/private";
import { logger } from "#lib/server/logger.ts";

const SITEVERIFY_URL = "https://challenges.cloudflare.com/turnstile/v0/siteverify";

type SiteverifyResult = {
  success: boolean;
  "error-codes"?: string[];
};

/**
 * Checks a Turnstile token with Cloudflare. Tokens are single-use and expire after
 * 5 minutes, so a resubmitted form needs a fresh one. Which hostnames may use the
 * widget is set in the Cloudflare dashboard.
 */
export async function verifyTurnstile(token: string, ip: string | null): Promise<boolean> {
  if (!token || token.length > 2048) return false;

  const body = new FormData();
  body.set("secret", TURNSTILE_SECRET_KEY);
  body.set("response", token);
  if (ip) body.set("remoteip", ip);

  try {
    const response = await fetch(SITEVERIFY_URL, {
      method: "POST",
      body,
      signal: AbortSignal.timeout(8_000)
    });
    const result = (await response.json()) as SiteverifyResult;
    if (!result.success) logger.info({ errors: result["error-codes"] }, "turnstile rejected");

    return result.success;
  } catch (err) {
    // Fail closed: without a verdict we can't tell a patient from a bot.
    logger.error({ err }, "turnstile verification failed");
    return false;
  }
}
