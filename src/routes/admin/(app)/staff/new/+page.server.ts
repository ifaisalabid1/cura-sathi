import { fail, redirect } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_STAFF } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { inviteStaffInput } from "#lib/server/modules/staff/schemas.ts";
import { inviteStaff } from "#lib/server/modules/staff/service.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { user: ["create"] });

  return { form: await superValidate(zod4(inviteStaffInput)) };
};

export const actions: Actions = {
  default: async (event) => {
    const form = await superValidate(event.request, zod4(inviteStaffInput));
    if (!form.valid) return fail(400, { form });

    let invited;
    try {
      invited = await inviteStaff(actorFrom(event), form.data);
    } catch (err) {
      return failWith(form, err);
    }

    redirect(303, `${ADMIN_STAFF}/${invited.id}`);
  }
};
