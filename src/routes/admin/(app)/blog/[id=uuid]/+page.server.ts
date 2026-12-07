import { fail } from "@sveltejs/kit";
import { message, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { ADMIN_BLOG } from "#lib/admin-paths.ts";
import { actorFrom } from "#lib/server/http/actor.ts";
import { failWith } from "#lib/server/http/forms.ts";
import { publishingActions } from "#lib/server/http/publishing.ts";
import { blogPostInput } from "#lib/server/modules/blog/schemas.ts";
import {
  deleteBlogPost,
  getBlogPost,
  setBlogPostStatus,
  updateBlogPost
} from "#lib/server/modules/blog/service.ts";
import { authorize } from "#lib/server/modules/shared/actor.ts";
import { blogPostFormOptions } from "../options.server.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async (event) => {
  authorize(actorFrom(event), { content: ["update"] });

  const [post, options] = await Promise.all([getBlogPost(event.params.id), blogPostFormOptions()]);
  const form = await superValidate(post, zod4(blogPostInput), { errors: false });
  const { id, title, slug, status, publishedAt, createdAt, updatedAt, author } = post;

  return {
    post: { id, title, slug, status, publishedAt, createdAt, updatedAt, author: author?.name },
    form,
    options
  };
};

export const actions: Actions = {
  save: async (event) => {
    const form = await superValidate(event.request, zod4(blogPostInput));
    if (!form.valid) return fail(400, { form });

    try {
      const saved = await updateBlogPost(actorFrom(event), event.params.id, form.data);
      // Show the slug that was made from the title when the field was left blank.
      form.data.slug = saved.slug;
    } catch (err) {
      return failWith(form, err);
    }

    return message(form, { type: "success", text: "Changes saved." });
  },

  ...publishingActions({
    setStatus: setBlogPostStatus,
    remove: deleteBlogPost,
    listPath: ADMIN_BLOG
  })
};
