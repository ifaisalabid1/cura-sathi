import { fail } from "@sveltejs/kit";
import { message, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_TESTIMONIALS } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { publishingActions } from "#lib/server/http/publishing.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { testimonialInput } from "#lib/server/modules/testimonial/schemas.ts";
import {
  deleteTestimonial,
  getTestimonial,
  setTestimonialStatus,
  updateTestimonial
} from "#lib/server/modules/testimonial/service.ts";
import { testimonialFormOptions } from "../options.server.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { content: ["update"] });

  const [testimonial, options] = await Promise.all([
    getTestimonial(event.params.id),
    testimonialFormOptions()
  ]);
  const form = await superValidate(testimonial, zod4(testimonialInput), { errors: false });
  const { id, patientName, status, updatedAt } = testimonial;

  return { testimonial: { id, patientName, status, updatedAt }, form, options };
};

export const actions: Actions = {
  save: async (event) => {
    const form = await superValidate(event.request, zod4(testimonialInput));
    if (!form.valid) return fail(400, { form });

    try {
      await updateTestimonial(actorFrom(event), event.params.id, form.data);
    } catch (err) {
      return failWith(form, err);
    }

    return message(form, { type: "success", text: "Changes saved." });
  },

  ...publishingActions({
    setStatus: setTestimonialStatus,
    remove: deleteTestimonial,
    listPath: ADMIN_TESTIMONIALS
  })
};
