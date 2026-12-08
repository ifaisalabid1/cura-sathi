import { fail, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { uploadImageInput } from "#lib/media-library.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { submitForm } from "#lib/server/http/forms.ts";
import { getImages, uploadLibraryImage } from "#lib/server/modules/media/service.ts";
import { parseListQuery } from "#lib/server/modules/shared/listing.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  const query = parseListQuery(event.url);
  const [images, uploadForm] = await Promise.all([
    getImages(actorFrom(event), query),
    superValidate(zod4(uploadImageInput))
  ]);

  return { query, images, uploadForm };
};

export const actions: Actions = {
  upload: async (event) => {
    const form = await superValidate(event.request, zod4(uploadImageInput));
    // Superforms' `fail`, not SvelteKit's: it takes the file out, which can't be sent back.
    if (!form.valid) return fail(400, { form });

    return submitForm(
      form,
      () => uploadLibraryImage(actorFrom(event), form.data),
      "Image uploaded."
    );
  }
};
