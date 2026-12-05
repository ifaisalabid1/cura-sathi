import { dev } from "$app/env";
import { ORIGIN, BETTER_AUTH_SECRET } from "$app/env/private";
import { betterAuth } from "better-auth/minimal";
import { drizzleAdapter } from "better-auth/adapters/drizzle";
import { admin } from "better-auth/plugins/admin";
import { twoFactor } from "better-auth/plugins/two-factor";
import { sveltekitCookies } from "better-auth/svelte-kit";
import { getRequestEvent } from "$app/server";
import { db } from "#lib/server/db/index.ts";
import { ac, roles } from "#lib/server/permissions.ts";

export const auth = betterAuth({
  appName: "Bondhu Care",
  baseURL: ORIGIN,
  secret: BETTER_AUTH_SECRET,
  database: drizzleAdapter(db, { provider: "pg" }),
  emailAndPassword: {
    enabled: true,
    // Staff accounts are created by an admin, never by public sign-up.
    disableSignUp: true,
    minPasswordLength: 12,
    revokeSessionsOnPasswordReset: true
  },
  session: {
    expiresIn: 60 * 60 * 24 * 7, // 7 days
    updateAge: 60 * 60 * 24 // refresh the expiry at most once a day
  },
  rateLimit: {
    // better-auth only turns this on when NODE_ENV=production, which `bun ./build` does not set.
    enabled: !dev,
    // Stored in Postgres so limits survive restarts.
    storage: "database",
    customRules: {
      "/sign-in/email": { window: 60, max: 5 },
      "/two-factor/verify-totp": { window: 60, max: 5 },
      "/two-factor/verify-backup-code": { window: 60, max: 5 }
    }
  },
  advanced: {
    // Set by Caddy from the real client IP (configured in the deployment step).
    ipAddress: { ipAddressHeaders: ["x-real-ip"] }
  },
  plugins: [
    admin({ ac, roles, defaultRole: "case_manager", adminRoles: ["admin"] }),
    twoFactor({ issuer: "Bondhu Care" }),
    sveltekitCookies(getRequestEvent) // make sure this is the last plugin in the array
  ]
});

export type AuthSession = typeof auth.$Infer.Session;
