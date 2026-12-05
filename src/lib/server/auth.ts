import { ORIGIN, BETTER_AUTH_SECRET } from "$app/env/private";
import { betterAuth } from "better-auth/minimal";
import { drizzleAdapter } from "better-auth/adapters/drizzle";
import { admin } from "better-auth/plugins/admin";
import { twoFactor } from "better-auth/plugins/two-factor";
import { sveltekitCookies } from "better-auth/svelte-kit";
import { getRequestEvent } from "$app/server";
import { db } from "#lib/server/db/index.ts";

export const auth = betterAuth({
  appName: "Bondhu Care",
  baseURL: ORIGIN,
  secret: BETTER_AUTH_SECRET,
  database: drizzleAdapter(db, { provider: "pg" }),
  emailAndPassword: { enabled: true },
  plugins: [
    admin(),
    twoFactor({ issuer: "Bondhu Care" }),
    sveltekitCookies(getRequestEvent) // make sure this is the last plugin in the array
  ]
});
