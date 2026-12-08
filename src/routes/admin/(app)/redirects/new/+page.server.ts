import { fail, redirect } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_REDIRECTS } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { redirectInput } from "#lib/server/modules/redirect/schemas.ts";
import { createRedirect } from "#lib/server/modules/redirect/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { redirect: ["manage"] });

  return { form: await superValidate(zod4(redirectInput)) };
};

export const actions: Actions = {
  default: async (event) => {
    const form = await superValidate(event.request, zod4(redirectInput));
    if (!form.valid) return fail(400, { form });

    let created;
    try {
      created = await createRedirect(actorFrom(event), form.data);
    } catch (err) {
      return failWith(form, err);
    }

    redirect(303, `${ADMIN_REDIRECTS}/${created.id}`);
  }
};
