import { fail, redirect } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_SPECIALITIES } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { specialityInput } from "#lib/server/modules/speciality/schemas.ts";
import { createSpeciality } from "#lib/server/modules/speciality/service.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { catalogue: ["create"] });

  return { form: await superValidate(zod4(specialityInput)) };
};

export const actions: Actions = {
  default: async (event) => {
    const form = await superValidate(event.request, zod4(specialityInput));
    if (!form.valid) return fail(400, { form });

    let created;
    try {
      created = await createSpeciality(actorFrom(event), form.data);
    } catch (err) {
      return failWith(form, err);
    }

    redirect(303, `${ADMIN_SPECIALITIES}/${created.id}`);
  }
};
