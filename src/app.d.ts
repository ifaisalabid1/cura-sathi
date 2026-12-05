import type { AuthSession } from "#lib/server/auth.ts";
import type { Logger } from "#lib/server/logger.ts";

// See https://svelte.dev/docs/kit/types#app.d.ts
declare global {
  namespace App {
    interface Error {
      /** Request id shown to the user so support can find the matching log line. */
      errorId?: string;
    }

    interface Locals {
      requestId: string;
      log: Logger;
      /** Set on `/admin` requests only. */
      user?: AuthSession["user"];
      session?: AuthSession["session"];
    }

    namespace Superforms {
      /** The form-level message shown above the fields, e.g. after a failed sign-in. */
      type Message = { type: "error" | "success"; text: string };
    }

    // interface PageData {}
    // interface PageState {}
    // interface Platform {}
  }
}

export {};
