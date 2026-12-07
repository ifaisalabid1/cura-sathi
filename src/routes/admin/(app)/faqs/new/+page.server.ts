import { fail, redirect } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_FAQS } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { faqInput } from "#lib/server/modules/faq/schemas.ts";
import { createFaq } from "#lib/server/modules/faq/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { faqFormOptions } from "../options.server.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { content: ["create"] });

  const [form, options] = await Promise.all([superValidate(zod4(faqInput)), faqFormOptions()]);

  return { form, options };
};

export const actions: Actions = {
  default: async (event) => {
    const form = await superValidate(event.request, zod4(faqInput));
    if (!form.valid) return fail(400, { form });

    let created;
    try {
      created = await createFaq(actorFrom(event), form.data);
    } catch (err) {
      return failWith(form, err);
    }

    redirect(303, `${ADMIN_FAQS}/${created.id}`);
  }
};
