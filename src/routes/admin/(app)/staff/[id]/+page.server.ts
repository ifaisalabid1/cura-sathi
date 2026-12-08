import { fail, type Action } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { isStaffRole } from "#lib/permissions.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failAction, submitForm } from "#lib/server/http/forms.ts";
import type { Actor } from "#lib/server/modules/shared/actor.ts";
import { staffInput } from "#lib/server/modules/staff/schemas.ts";
import {
  deactivateStaff,
  getStaffAccount,
  reactivateStaff,
  resendInvitation,
  resetTwoFactor,
  updateStaff
} from "#lib/server/modules/staff/service.ts";
import type { Actions, PageServerLoad, RouteParams } from "./$types";

export const load: PageServerLoad = async (event) => {
  const actor = actorFrom(event);
  const account = await getStaffAccount(actor, event.params.id);

  const role = isStaffRole(account.role) ? account.role : undefined;
  const form = await superValidate({ name: account.name, role }, zod4(staffInput), {
    errors: false
  });

  return { account, form, self: account.id === actor.id };
};

/** A button's action: nothing back when it's done, `{ error }` when it's refused. */
function buttonAction(task: (actor: Actor, id: string) => Promise<void>): Action<RouteParams> {
  return async (event) => {
    try {
      await task(actorFrom(event), event.params.id);
    } catch (err) {
      return failAction(err);
    }
  };
}

export const actions: Actions = {
  save: async (event) => {
    const form = await superValidate(event.request, zod4(staffInput));
    if (!form.valid) return fail(400, { form });

    return submitForm(
      form,
      () => updateStaff(actorFrom(event), event.params.id, form.data),
      "Changes saved."
    );
  },

  resendInvitation: buttonAction(resendInvitation),
  resetTwoFactor: buttonAction(resetTwoFactor),
  deactivate: buttonAction(deactivateStaff),
  reactivate: buttonAction(reactivateStaff)
};
