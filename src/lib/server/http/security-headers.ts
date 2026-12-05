import type { Handle } from "@sveltejs/kit/hooks";
import { withHeaders } from "./headers.ts";

// Content-Security-Policy is configured in vite.config.ts so SvelteKit can add nonces/hashes.
const SECURITY_HEADERS = {
  "x-content-type-options": "nosniff",
  "referrer-policy": "strict-origin-when-cross-origin",
  "permissions-policy": "camera=(), microphone=(), geolocation=(), payment=(), usb=()",
  "cross-origin-opener-policy": "same-origin",
  "x-frame-options": "DENY"
} as const;

export const securityHeaders: Handle = async ({ event, resolve }) => {
  return withHeaders(await resolve(event), SECURITY_HEADERS);
};
