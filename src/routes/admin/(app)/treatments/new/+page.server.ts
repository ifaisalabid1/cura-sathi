import { fail, redirect } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_TREATMENTS } from "#lib/admin-paths.ts";
import { toSelectOptions } from "#lib/publishing.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { getSpecialityOptions } from "#lib/server/modules/speciality/service.ts";
import { treatmentInput } from "#lib/server/modules/treatment/schemas.ts";
import { createTreatment } from "#lib/server/modules/treatment/service.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { catalogue: ["create"] });

  const [form, specialities] = await Promise.all([
    superValidate(zod4(treatmentInput)),
    getSpecialityOptions()
  ]);

  return { form, specialities: toSelectOptions(specialities) };
};

export const actions: Actions = {
  default: async (event) => {
    const form = await superValidate(event.request, zod4(treatmentInput));
    if (!form.valid) return fail(400, { form });

    let created;
    try {
      created = await createTreatment(actorFrom(event), form.data);
    } catch (err) {
      return failWith(form, err);
    }

    redirect(303, `${ADMIN_TREATMENTS}/${created.id}`);
  }
};
