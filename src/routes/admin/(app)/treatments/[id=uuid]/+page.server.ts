import { fail } from "@sveltejs/kit";
import { message, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_TREATMENTS } from "#lib/admin-paths.ts";
import { toSelectOptions } from "#lib/publishing.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { publishingActions } from "#lib/server/http/publishing.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { getSpecialityOptions } from "#lib/server/modules/speciality/service.ts";
import { treatmentInput } from "#lib/server/modules/treatment/schemas.ts";
import {
  deleteTreatment,
  getTreatment,
  setTreatmentStatus,
  updateTreatment
} from "#lib/server/modules/treatment/service.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { catalogue: ["update"] });

  const [treatment, specialities] = await Promise.all([
    getTreatment(event.params.id),
    getSpecialityOptions()
  ]);
  const form = await superValidate(treatment, zod4(treatmentInput), { errors: false });
  const { id, name, slug, status, publishedAt, updatedAt } = treatment;

  return {
    treatment: { id, name, slug, status, publishedAt, updatedAt },
    form,
    specialities: toSelectOptions(specialities)
  };
};

export const actions: Actions = {
  save: async (event) => {
    const form = await superValidate(event.request, zod4(treatmentInput));
    if (!form.valid) return fail(400, { form });

    try {
      const saved = await updateTreatment(actorFrom(event), event.params.id, form.data);
      // Show the slug that was made from the name when the field was left blank.
      form.data.slug = saved.slug;
    } catch (err) {
      return failWith(form, err);
    }

    return message(form, { type: "success", text: "Changes saved." });
  },

  ...publishingActions({
    setStatus: setTreatmentStatus,
    remove: deleteTreatment,
    listPath: ADMIN_TREATMENTS
  })
};
