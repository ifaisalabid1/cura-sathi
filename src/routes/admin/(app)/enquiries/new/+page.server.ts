import { fail, redirect } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_ENQUIRIES } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { createStaffEnquiry } from "#lib/server/modules/enquiry/case-service.ts";
import { staffEnquiryInput } from "#lib/server/modules/enquiry/schemas.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { enquiryFormOptions } from "../options.server.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { enquiry: ["update"] });

  const [form, options] = await Promise.all([
    // Most patients use WhatsApp: start with the box ticked.
    superValidate({ whatsappAvailable: true }, zod4(staffEnquiryInput), { errors: false }),
    enquiryFormOptions()
  ]);

  return { form, options };
};

export const actions: Actions = {
  default: async (event) => {
    const form = await superValidate(event.request, zod4(staffEnquiryInput));
    if (!form.valid) return fail(400, { form });

    let created;
    try {
      created = await createStaffEnquiry(actorFrom(event), form.data);
    } catch (err) {
      return failWith(form, err);
    }

    redirect(303, `${ADMIN_ENQUIRIES}/${created.id}`);
  }
};
