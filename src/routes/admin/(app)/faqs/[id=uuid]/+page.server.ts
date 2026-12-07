import { fail } from "@sveltejs/kit";
import { message, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_FAQS } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { publishingActions } from "#lib/server/http/publishing.ts";
import { faqInput } from "#lib/server/modules/faq/schemas.ts";
import { deleteFaq, getFaq, setFaqStatus, updateFaq } from "#lib/server/modules/faq/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { faqFormOptions } from "../options.server.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { content: ["update"] });

  const [faq, options] = await Promise.all([getFaq(event.params.id), faqFormOptions()]);
  const form = await superValidate(faq, zod4(faqInput), { errors: false });
  const { id, question, status, updatedAt } = faq;

  return { faq: { id, question, status, updatedAt }, form, options };
};

export const actions: Actions = {
  save: async (event) => {
    const form = await superValidate(event.request, zod4(faqInput));
    if (!form.valid) return fail(400, { form });

    try {
      await updateFaq(actorFrom(event), event.params.id, form.data);
    } catch (err) {
      return failWith(form, err);
    }

    return message(form, { type: "success", text: "Changes saved." });
  },

  ...publishingActions({ setStatus: setFaqStatus, remove: deleteFaq, listPath: ADMIN_FAQS })
};
