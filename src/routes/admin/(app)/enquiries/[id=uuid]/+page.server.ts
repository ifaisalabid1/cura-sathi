import { fail } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { NEXT_STATUSES } from "#lib/enquiry-workflow.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { submitForm } from "#lib/server/http/forms.ts";
import {
  addEnquiryNote,
  assignEnquiry,
  getCaseHandlers,
  getEnquiry,
  setEnquiryStatus
} from "#lib/server/modules/enquiry/case-service.ts";
import { assignInput, noteInput, statusChangeInput } from "#lib/server/modules/enquiry/schemas.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  const actor = actorFrom(event);
  const [enquiry, handlers] = await Promise.all([
    getEnquiry(actor, event.params.id),
    getCaseHandlers(actor)
  ]);

  // The page rebuilds these forms whenever the case changes: an id per version keeps
  // the new forms apart from the ones they replace.
  const version = enquiry.updatedAt.getTime();
  const [statusForm, assignForm, noteForm] = await Promise.all([
    // Start on the most likely next step, so the select never offers the current status.
    superValidate(
      { status: NEXT_STATUSES[enquiry.status][0] ?? enquiry.status },
      zod4(statusChangeInput),
      { id: `status-${version}`, errors: false }
    ),
    superValidate({ assigneeId: enquiry.assignedToId }, zod4(assignInput), {
      id: `assign-${version}`,
      errors: false
    }),
    superValidate(zod4(noteInput))
  ]);

  return { enquiry, handlers, statusForm, assignForm, noteForm };
};

export const actions: Actions = {
  status: async (event) => {
    const form = await superValidate(event.request, zod4(statusChangeInput));
    if (!form.valid) return fail(400, { form });

    return submitForm(
      form,
      () => setEnquiryStatus(actorFrom(event), event.params.id, form.data),
      "Status changed."
    );
  },

  assign: async (event) => {
    const form = await superValidate(event.request, zod4(assignInput));
    if (!form.valid) return fail(400, { form });

    return submitForm(
      form,
      () => assignEnquiry(actorFrom(event), event.params.id, form.data.assigneeId),
      form.data.assigneeId ? "Case assigned." : "Case unassigned."
    );
  },

  note: async (event) => {
    const form = await superValidate(event.request, zod4(noteInput));
    if (!form.valid) return fail(400, { form });

    return submitForm(
      form,
      () => addEnquiryNote(actorFrom(event), event.params.id, form.data.body),
      "Note added."
    );
  }
};
