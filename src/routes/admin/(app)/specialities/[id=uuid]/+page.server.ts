import { fail } from "@sveltejs/kit";
import { message, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_SPECIALITIES } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { publishingActions } from "#lib/server/http/publishing.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { specialityInput } from "#lib/server/modules/speciality/schemas.ts";
import {
  deleteSpeciality,
  getSpeciality,
  setSpecialityStatus,
  updateSpeciality
} from "#lib/server/modules/speciality/service.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { catalogue: ["update"] });

  const speciality = await getSpeciality(event.params.id);
  const form = await superValidate(speciality, zod4(specialityInput), { errors: false });
  const { id, name, slug, status, publishedAt, updatedAt } = speciality;

  return { speciality: { id, name, slug, status, publishedAt, updatedAt }, form };
};

export const actions: Actions = {
  save: async (event) => {
    const form = await superValidate(event.request, zod4(specialityInput));
    if (!form.valid) return fail(400, { form });

    try {
      const saved = await updateSpeciality(actorFrom(event), event.params.id, form.data);
      // Show the slug that was made from the name when the field was left blank.
      form.data.slug = saved.slug;
    } catch (err) {
      return failWith(form, err);
    }

    return message(form, { type: "success", text: "Changes saved." });
  },

  ...publishingActions({
    setStatus: setSpecialityStatus,
    remove: deleteSpeciality,
    listPath: ADMIN_SPECIALITIES
  })
};
