import { fail, redirect, type RequestEvent } from "@sveltejs/kit";
import { z } from "zod";
import type { PublishStatus } from "#lib/publishing.ts";
import { publishStatus } from "#lib/server/db/schema/index.ts";
import { ValidationError } from "#lib/server/errors.ts";
import type { Actor } from "#lib/server/modules/shared/actor.ts";
import { actorFrom } from "./actor.ts";

type Event = RequestEvent<{ id: string }>;

type Handlers = {
  setStatus: (actor: Actor, id: string, status: PublishStatus) => Promise<unknown>;
  remove: (actor: Actor, id: string) => Promise<unknown>;
  /** Where to go once the record is deleted: its list page. */
  listPath: string;
};

const statusInput = z.object({ status: z.enum(publishStatus.enumValues) });

/** A `ValidationError` as `fail(400, { error })`, for the page to show. Anything else is rethrown. */
function failAction(err: unknown) {
  if (!(err instanceof ValidationError)) throw err;
  return fail(400, { error: err.message });
}

/**
 * The `status` and `delete` actions of a page that edits one publishable record,
 * e.g. `/admin/specialities/[id]`. The buttons post to `?/status` and `?/delete`.
 */
export function publishingActions({ setStatus, remove, listPath }: Handlers) {
  return {
    status: async (event: Event) => {
      const parsed = statusInput.safeParse(Object.fromEntries(await event.request.formData()));
      if (!parsed.success) return fail(400, { error: "Choose a status." });

      try {
        await setStatus(actorFrom(event), event.params.id, parsed.data.status);
      } catch (err) {
        return failAction(err);
      }
    },

    delete: async (event: Event) => {
      try {
        await remove(actorFrom(event), event.params.id);
      } catch (err) {
        return failAction(err);
      }

      redirect(303, listPath);
    }
  };
}
