import { fail, redirect } from "@sveltejs/kit";
import { superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_BLOG } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { blogPostInput } from "#lib/server/modules/blog/schemas.ts";
import { createBlogPost } from "#lib/server/modules/blog/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { blogPostFormOptions } from "../options.server.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { content: ["create"] });

  const [form, options] = await Promise.all([
    superValidate(zod4(blogPostInput)),
    blogPostFormOptions()
  ]);

  return { form, options };
};

export const actions: Actions = {
  default: async (event) => {
    const form = await superValidate(event.request, zod4(blogPostInput));
    if (!form.valid) return fail(400, { form });

    let created;
    try {
      created = await createBlogPost(actorFrom(event), form.data);
    } catch (err) {
      return failWith(form, err);
    }

    redirect(303, `${ADMIN_BLOG}/${created.id}`);
  }
};
