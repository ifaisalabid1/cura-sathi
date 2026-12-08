import { error } from "@sveltejs/kit";
import { db, type Transaction } from "#lib/server/db/index.ts";
import { ValidationError } from "#lib/server/errors.ts";
import { withContentHtml } from "#lib/server/rich-text.ts";
import { publicPath } from "#lib/public-paths.ts";
import { changesBetween, recordAudit } from "../audit/service.ts";
import { findDoctorById } from "../doctor/repository.ts";
import { assertPublicImages } from "../media/service.ts";
import { redirectMovedPage } from "../redirect/service.ts";
import { authorize, type Actor } from "../shared/actor.ts";
import type { ListQuery } from "../shared/listing.ts";
import { assertPublishedParent, statusValues, type PublishStatus } from "../shared/publishing.ts";
import { rethrowIfMissingReference } from "../shared/selection.ts";
import { rethrowSlugTaken, slugFor } from "../shared/slug.ts";
import { findSpecialityById } from "../speciality/repository.ts";
import {
  deleteBlogPostById,
  findBlogPostById,
  findBlogPostForUpdate,
  insertBlogPost,
  listBlogPosts,
  updateBlogPostById,
  type BlogPost,
  type BlogPostDetail
} from "./repository.ts";
import type { BlogPostInput } from "./schemas.ts";

const ENTITY = "blog_post";
const SLUG_CONSTRAINT = "blog_post_slug_unique";

export type { BlogPost, BlogPostDetail };

/**
 * A live post needs its text, and the speciality and reviewing doctor it links to
 * must be live too. If one of those is unpublished later, the post page leaves its
 * link out instead.
 */
async function assertPublishable(
  post: Pick<BlogPost, "content" | "specialityId" | "reviewedById">,
  tx: Transaction
): Promise<void> {
  if (!post.content) {
    throw new ValidationError("A published post needs its text.", "content");
  }

  if (post.specialityId) {
    const found = await findSpecialityById(post.specialityId, tx);
    if (!found) throw new ValidationError("Choose a speciality.", "specialityId");
    assertPublishedParent(found, "speciality", "specialityId");
  }

  if (post.reviewedById) {
    const found = await findDoctorById(post.reviewedById, tx);
    if (!found) throw new ValidationError("Choose the reviewing doctor.", "reviewedById");
    assertPublishedParent(found, "doctor", "reviewedById");
  }
}

export function getBlogPosts(query: ListQuery) {
  return listBlogPosts(query);
}

/** A post and its author's name, for the edit form. */
export async function getBlogPost(id: string): Promise<BlogPostDetail> {
  const found = await findBlogPostById(id);
  if (!found) error(404, "Blog post not found.");

  return found;
}

/** The person creating the post is recorded as its author. */
export async function createBlogPost(actor: Actor, input: BlogPostInput): Promise<BlogPost> {
  authorize(actor, { content: ["create"] });
  const slug = slugFor(input.title, input.slug);

  try {
    return await db.transaction(async (tx) => {
      await assertPublicImages({ coverImageId: input.coverImageId }, tx);

      const created = await insertBlogPost(
        withContentHtml({ ...input, slug, authorId: actor.id }),
        tx
      );
      await recordAudit(tx, actor, {
        action: `${ENTITY}.create`,
        entityType: ENTITY,
        entityId: created.id,
        changes: changesBetween({}, created)
      });

      return created;
    });
  } catch (err) {
    rethrowIfMissingReference(err);
    rethrowSlugTaken(err, SLUG_CONSTRAINT);
  }
}

export async function updateBlogPost(
  actor: Actor,
  id: string,
  input: BlogPostInput
): Promise<BlogPost> {
  authorize(actor, { content: ["update"] });
  const slug = slugFor(input.title, input.slug);

  try {
    return await db.transaction(async (tx) => {
      const before = await findBlogPostForUpdate(id, tx);
      if (!before) error(404, "Blog post not found.");
      await assertPublicImages({ coverImageId: input.coverImageId }, tx);
      if (before.status === "published") await assertPublishable(input, tx);

      const after = await updateBlogPostById(id, withContentHtml({ ...input, slug }), tx);

      // A page that was ever public may be indexed or linked: keep its old URL working.
      if (before.publishedAt && before.slug !== after.slug) {
        await redirectMovedPage(
          publicPath.blogPost(before.slug),
          publicPath.blogPost(after.slug),
          tx
        );
      }

      const changes = changesBetween(before, after);
      if (Object.keys(changes).length > 0) {
        await recordAudit(tx, actor, {
          action: `${ENTITY}.update`,
          entityType: ENTITY,
          entityId: id,
          changes
        });
      }

      return after;
    });
  } catch (err) {
    rethrowIfMissingReference(err);
    rethrowSlugTaken(err, SLUG_CONSTRAINT);
  }
}

export async function setBlogPostStatus(
  actor: Actor,
  id: string,
  status: PublishStatus
): Promise<BlogPost> {
  authorize(actor, { content: ["publish"] });

  return db.transaction(async (tx) => {
    const before = await findBlogPostForUpdate(id, tx);
    if (!before) error(404, "Blog post not found.");
    if (before.status === status) return before;

    if (status === "published") await assertPublishable(before, tx);

    const after = await updateBlogPostById(id, statusValues(before, status), tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.status_change`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, after)
    });

    return after;
  });
}

export async function deleteBlogPost(actor: Actor, id: string): Promise<void> {
  authorize(actor, { content: ["delete"] });

  await db.transaction(async (tx) => {
    const before = await findBlogPostForUpdate(id, tx);
    if (!before) return;
    if (before.status === "published") {
      throw new ValidationError("Unpublish this post before deleting it.");
    }

    await deleteBlogPostById(id, tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.delete`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, {})
    });
  });
}
