import { fail, redirect } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_MEDIA } from "#lib/admin-paths.ts";
import { imageDetailsInput } from "#lib/media-library.ts";
import { can } from "#lib/permissions.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failAction, submitForm } from "#lib/server/http/forms.ts";
import { deleteImage, getImage, updateImage } from "#lib/server/modules/media/service.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  const actor = actorFrom(event);
  const { image, uses } = await getImage(actor, event.params.id);
  const form = await superValidate({ alt: image.alt ?? "" }, zod4(imageDetailsInput), {
    errors: false
  });

  return { image, uses, form, canDelete: can(actor.role, { media: ["delete"] }) };
};

export const actions: Actions = {
  save: async (event) => {
    const form = await superValidate(event.request, zod4(imageDetailsInput));
    if (!form.valid) return fail(400, { form });

    return submitForm(
      form,
      () => updateImage(actorFrom(event), event.params.id, form.data),
      "Changes saved."
    );
  },

  delete: async (event) => {
    try {
      await deleteImage(actorFrom(event), event.params.id);
    } catch (err) {
      return failAction(err);
    }

    redirect(303, ADMIN_MEDIA);
  }
};
