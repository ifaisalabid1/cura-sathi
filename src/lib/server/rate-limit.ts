import { RateLimiterPostgres, RateLimiterRes } from "rate-limiter-flexible";
import { pool } from "#lib/server/db/index.ts";
import { logger } from "#lib/server/logger.ts";

/**
 * All limiters share the `rate_limiter` table (created by our migrations, hence
 * `tableCreated`); `keyPrefix` keeps their counters apart.
 */
const store = { storeClient: pool, tableName: "rate_limiter", tableCreated: true };

/**
 * Enquiries per IP address per hour. Generous, because many patients share an IP
 * behind mobile carrier NAT.
 */
export const enquiryLimiter = new RateLimiterPostgres({
  ...store,
  keyPrefix: "enquiry",
  points: 10,
  duration: 60 * 60
});

/**
 * Counts one attempt for `key` and reports whether it is within the limit.
 * If the store is unreachable the attempt is allowed: losing a patient's enquiry
 * costs more than letting a few extra through.
 */
export async function withinLimit(limiter: RateLimiterPostgres, key: string): Promise<boolean> {
  try {
    await limiter.consume(key);
    return true;
  } catch (err) {
    if (err instanceof RateLimiterRes) return false;

    logger.error({ err }, "rate limiter unavailable");
    return true;
  }
}
