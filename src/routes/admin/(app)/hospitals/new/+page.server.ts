import { fail, redirect } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_HOSPITALS } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { hospitalInput } from "#lib/server/modules/hospital/schemas.ts";
import { createHospital } from "#lib/server/modules/hospital/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { hospitalFormOptions } from "../options.server.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { catalogue: ["create"] });

  const [form, options] = await Promise.all([
    superValidate(zod4(hospitalInput)),
    hospitalFormOptions()
  ]);

  return { form, options };
};

export const actions: Actions = {
  default: async (event) => {
    const form = await superValidate(event.request, zod4(hospitalInput));
    if (!form.valid) return fail(400, { form });

    let created;
    try {
      created = await createHospital(actorFrom(event), form.data);
    } catch (err) {
      return failWith(form, err);
    }

    redirect(303, `${ADMIN_HOSPITALS}/${created.id}`);
  }
};
