import { dev } from "$app/env";
import { ORIGIN, BETTER_AUTH_SECRET } from "$app/env/private";
import { betterAuth } from "better-auth/minimal";
import { drizzleAdapter } from "better-auth/adapters/drizzle";
import { admin } from "better-auth/plugins/admin";
import { twoFactor } from "better-auth/plugins/two-factor";
import { sveltekitCookies } from "better-auth/svelte-kit";
import { getRequestEvent } from "$app/server";
import { db } from "#lib/server/db/index.ts";
import { queueEmail } from "#lib/server/jobs/send-email.ts";
import { hasPassword } from "#lib/server/modules/staff/repository.ts";
import { PASSWORD_MAX_LENGTH, PASSWORD_MIN_LENGTH } from "#lib/password-policy.ts";
import { ac, roles } from "#lib/permissions.ts";

/** Reset links work for an hour. */
const RESET_LINK_SECONDS = 60 * 60;

export const auth = betterAuth({
  appName: "Bondhu Care",
  baseURL: ORIGIN,
  secret: BETTER_AUTH_SECRET,
  database: drizzleAdapter(db, { provider: "pg" }),
  emailAndPassword: {
    enabled: true,
    // Staff accounts are created by an admin, never by public sign-up.
    disableSignUp: true,
    minPasswordLength: PASSWORD_MIN_LENGTH,
    maxPasswordLength: PASSWORD_MAX_LENGTH,
    resetPasswordTokenExpiresIn: RESET_LINK_SECONDS,
    revokeSessionsOnPasswordReset: true,
    sendResetPassword: async ({ user, url }) => {
      // Loaded when needed: the templates are .svelte files, which the `auth` CLI
      // (`admin:create`, `auth:schema`) can't load along with this config.
      const { passwordResetEmail, staffInvitationEmail } =
        await import("#lib/server/email/messages.ts");
      // No password yet: an admin invited them (see `inviteStaff`), so welcome them instead.
      const email = (await hasPassword(user.id))
        ? await passwordResetEmail({ name: user.name, url })
        : await staffInvitationEmail({ name: user.name, url });

      await queueEmail(
        { ...email, to: user.email },
        // A late email holds a dead link, so give up after about 8 minutes of retries,
        // and drop the job (and its link) from the database once the link has expired.
        { retryLimit: 4, retentionSeconds: 15 * 60, deleteAfterSeconds: RESET_LINK_SECONDS }
      );
    }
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
      "/two-factor/verify-backup-code": { window: 60, max: 5 },
      // Each request sends an email: don't let anyone flood a staff inbox.
      "/request-password-reset": { window: 60 * 15, max: 3 },
      "/reset-password": { window: 60, max: 5 }
    }
  },
  advanced: {
    // Set by Caddy from the real client IP (configured in the deployment step).
    ipAddress: { ipAddressHeaders: ["x-real-ip"] }
  },
  plugins: [
    admin({
      ac,
      roles,
      defaultRole: "case_manager",
      adminRoles: ["admin"],
      bannedUserMessage: "This account has been deactivated. Ask an admin if you need access."
    }),
    twoFactor({ issuer: "Bondhu Care" }),
    sveltekitCookies(getRequestEvent) // make sure this is the last plugin in the array
  ]
});

export type AuthSession = typeof auth.$Infer.Session;
