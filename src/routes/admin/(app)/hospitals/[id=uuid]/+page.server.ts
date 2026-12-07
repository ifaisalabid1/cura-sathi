import { fail } from "@sveltejs/kit";
import { message, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_HOSPITALS } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { publishingActions } from "#lib/server/http/publishing.ts";
import { hospitalInput } from "#lib/server/modules/hospital/schemas.ts";
import {
  deleteHospital,
  getHospital,
  setHospitalStatus,
  updateHospital
} from "#lib/server/modules/hospital/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { hospitalFormOptions } from "../options.server.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { catalogue: ["update"] });

  const [hospital, options] = await Promise.all([
    getHospital(event.params.id),
    hospitalFormOptions()
  ]);
  const form = await superValidate(hospital, zod4(hospitalInput), { errors: false });
  const { id, name, slug, status, publishedAt, updatedAt } = hospital;

  return {
    hospital: { id, name, slug, status, publishedAt, updatedAt },
    form,
    options
  };
};

export const actions: Actions = {
  save: async (event) => {
    const form = await superValidate(event.request, zod4(hospitalInput));
    if (!form.valid) return fail(400, { form });

    try {
      const saved = await updateHospital(actorFrom(event), event.params.id, form.data);
      // Show the slug that was made from the name when the field was left blank.
      form.data.slug = saved.slug;
    } catch (err) {
      return failWith(form, err);
    }

    return message(form, { type: "success", text: "Changes saved." });
  },

  ...publishingActions({
    setStatus: setHospitalStatus,
    remove: deleteHospital,
    listPath: ADMIN_HOSPITALS
  })
};
