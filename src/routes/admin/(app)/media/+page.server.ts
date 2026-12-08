import { fail, superValidate, withFiles } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { uploadImageInput } from "#lib/media-library.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import {
  getImages,
  toLibraryImage,
  uploadLibraryImage
} from "#lib/server/modules/media/service.ts";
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

    let uploaded;
    try {
      uploaded = await uploadLibraryImage(actorFrom(event), form.data);
    } catch (err) {
      return failWith(form, err);
    }

    form.message = { type: "success", text: "Image uploaded." };
    // The image goes back too, for the picker to choose it straight away. `withFiles`
    // takes the file out of the form, as Superforms' own `message` would.
    return withFiles({ form, image: toLibraryImage(uploaded) });
  }
};
