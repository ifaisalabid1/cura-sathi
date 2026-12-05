import { fail, redirect } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_ENQUIRIES } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { getEnquiry, updateEnquiryDetails } from "#lib/server/modules/enquiry/case-service.ts";
import { enquiryDetailsInput } from "#lib/server/modules/enquiry/schemas.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { enquiryFormOptions } from "../../options.server.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  const actor = actorFrom(event);
  authorize(actor, { enquiry: ["update"] });

  const [enquiry, options] = await Promise.all([
    getEnquiry(actor, event.params.id),
    enquiryFormOptions()
  ]);
  const form = await superValidate(enquiry, zod4(enquiryDetailsInput), { errors: false });

  return { id: enquiry.id, number: enquiry.number, form, options };
};

export const actions: Actions = {
  default: async (event) => {
    const form = await superValidate(event.request, zod4(enquiryDetailsInput));
    if (!form.valid) return fail(400, { form });

    try {
      await updateEnquiryDetails(actorFrom(event), event.params.id, form.data);
    } catch (err) {
      return failWith(form, err);
    }

    redirect(303, `${ADMIN_ENQUIRIES}/${event.params.id}`);
  }
};
