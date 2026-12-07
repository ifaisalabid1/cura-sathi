import { fail } from "@sveltejs/kit";
import { message, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_CITIES } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { publishingActions } from "#lib/server/http/publishing.ts";
import { cityInput } from "#lib/server/modules/city/schemas.ts";
import {
  deleteCity,
  getCity,
  setCityStatus,
  updateCity
} from "#lib/server/modules/city/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { catalogue: ["update"] });

  const city = await getCity(event.params.id);
  const form = await superValidate(city, zod4(cityInput), { errors: false });
  const { id, name, slug, status, publishedAt, updatedAt } = city;

  return { city: { id, name, slug, status, publishedAt, updatedAt }, form };
};

export const actions: Actions = {
  save: async (event) => {
    const form = await superValidate(event.request, zod4(cityInput));
    if (!form.valid) return fail(400, { form });

    try {
      const saved = await updateCity(actorFrom(event), event.params.id, form.data);
      // Show the slug that was made from the name when the field was left blank.
      form.data.slug = saved.slug;
    } catch (err) {
      return failWith(form, err);
    }

    return message(form, { type: "success", text: "Changes saved." });
  },

  ...publishingActions({
    setStatus: setCityStatus,
    remove: deleteCity,
    listPath: ADMIN_CITIES
  })
};
