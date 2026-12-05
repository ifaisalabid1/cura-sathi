import type { Session, User } from "better-auth";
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
      user?: User;
      session?: Session;
    }

    // interface PageData {}
    // interface PageState {}
    // interface Platform {}
  }
}

export {};
