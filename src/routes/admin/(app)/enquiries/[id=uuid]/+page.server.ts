import { error, fail, redirect } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { z } from "zod";
import { R2_ENDPOINT } from "$app/env/private";
import { ADMIN_ENQUIRIES } from "#lib/admin-paths.ts";
import { NEXT_STATUSES } from "#lib/enquiry-workflow.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { submitForm } from "#lib/server/http/forms.ts";
import {
  addEnquiryNote,
  assignEnquiry,
  deleteEnquiry,
  getCaseHandlers,
  getEnquiry,
  getEnquiryHistory,
  reportDownloadUrl,
  setEnquiryStatus
} from "#lib/server/modules/enquiry/case-service.ts";
import { assignInput, noteInput, statusChangeInput } from "#lib/server/modules/enquiry/schemas.ts";
import type { Actions, PageServerLoad } from "./$types";

const downloadInput = z.object({ mediaId: z.uuid() });

export const load: PageServerLoad = async (event) => {
  const actor = actorFrom(event);
  const [enquiry, handlers, history] = await Promise.all([
    getEnquiry(actor, event.params.id),
    getCaseHandlers(actor),
    getEnquiryHistory(actor, event.params.id)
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

  return { enquiry, handlers, history, statusForm, assignForm, noteForm };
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
  },

  /**
   * Sends the browser to a short-lived link for the file. The form posts without
   * JavaScript enhancement, so the download starts and the case page stays open.
   */
  download: async (event) => {
    const input = downloadInput.safeParse(Object.fromEntries(await event.request.formData()));
    if (!input.success) error(400, "Choose a report to download.");

    const url = await reportDownloadUrl(actorFrom(event), event.params.id, input.data.mediaId);
    // SvelteKit only redirects to other sites that are allowed by name: here, R2.
    redirect(303, url, { external: [new URL(R2_ENDPOINT).origin] });
  },

  delete: async (event) => {
    await deleteEnquiry(actorFrom(event), event.params.id);
    redirect(303, ADMIN_ENQUIRIES);
  }
};
