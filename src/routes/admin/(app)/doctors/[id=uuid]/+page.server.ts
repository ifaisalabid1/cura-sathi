import { fail } from "@sveltejs/kit";
import { message, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_DOCTORS } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { publishingActions } from "#lib/server/http/publishing.ts";
import { doctorInput } from "#lib/server/modules/doctor/schemas.ts";
import {
  deleteDoctor,
  getDoctor,
  setDoctorStatus,
  updateDoctor
} from "#lib/server/modules/doctor/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { doctorFormOptions } from "../options.server.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { catalogue: ["update"] });

  const [doctor, options] = await Promise.all([getDoctor(event.params.id), doctorFormOptions()]);
  const form = await superValidate(doctor, zod4(doctorInput), { errors: false });
  const { id, name, slug, status, publishedAt, updatedAt } = doctor;

  return {
    doctor: { id, name, slug, status, publishedAt, updatedAt },
    form,
    options
  };
};

export const actions: Actions = {
  save: async (event) => {
    const form = await superValidate(event.request, zod4(doctorInput));
    if (!form.valid) return fail(400, { form });

    try {
      const saved = await updateDoctor(actorFrom(event), event.params.id, form.data);
      // Show the slug that was made from the name when the field was left blank.
      form.data.slug = saved.slug;
    } catch (err) {
      return failWith(form, err);
    }

    return message(form, { type: "success", text: "Changes saved." });
  },

  ...publishingActions({
    setStatus: setDoctorStatus,
    remove: deleteDoctor,
    listPath: ADMIN_DOCTORS
  })
};
