import { fail, redirect } from "@sveltejs/kit";
import { message, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_REDIRECTS } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { redirectInput } from "#lib/server/modules/redirect/schemas.ts";
import {
  deleteRedirect,
  getRedirect,
  updateRedirect
} from "#lib/server/modules/redirect/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { redirect: ["manage"] });

  const found = await getRedirect(event.params.id);
  const form = await superValidate(found, zod4(redirectInput), { errors: false });
  const { id, fromPath, hits, lastHitAt, createdAt, updatedAt } = found;

  return { redirect: { id, fromPath, hits, lastHitAt, createdAt, updatedAt }, form };
};

export const actions: Actions = {
  save: async (event) => {
    const form = await superValidate(event.request, zod4(redirectInput));
    if (!form.valid) return fail(400, { form });

    try {
      const saved = await updateRedirect(actorFrom(event), event.params.id, form.data);
      // Show the addresses as they were saved, e.g. with spaces encoded.
      form.data.fromPath = saved.fromPath;
      form.data.toPath = saved.toPath;
    } catch (err) {
      return failWith(form, err);
    }

    return message(form, { type: "success", text: "Changes saved." });
  },

  /** Redirects have no publishing step: deleting one is the only other action. */
  delete: async (event) => {
    await deleteRedirect(actorFrom(event), event.params.id);
    redirect(303, ADMIN_REDIRECTS);
  }
};
