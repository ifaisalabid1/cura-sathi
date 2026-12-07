import { and, desc, eq, ilike, type SQL } from "drizzle-orm";
import { db, type Executor, type Transaction } from "#lib/server/db/index.ts";
import { blogPost, speciality, user } from "#lib/server/db/schema/index.ts";
import { containsPattern, PAGE_SIZE, type ListQuery, type Page } from "../shared/listing.ts";

export type BlogPost = typeof blogPost.$inferSelect;
type BlogPostValues = typeof blogPost.$inferInsert;
export type BlogPostListItem = Pick<
  BlogPost,
  "id" | "title" | "slug" | "status" | "publishedAt" | "updatedAt"
> & {
  speciality: string | null;
  author: string | null;
};

export async function insertBlogPost(
  values: BlogPostValues,
  executor: Executor = db
): Promise<BlogPost> {
  const [row] = await executor.insert(blogPost).values(values).returning();
  return row;
}

/** Updates a post that exists: lock it with `findBlogPostForUpdate` first. */
export async function updateBlogPostById(
  id: string,
  values: Partial<BlogPostValues>,
  executor: Executor = db
): Promise<BlogPost> {
  const [row] = await executor.update(blogPost).set(values).where(eq(blogPost.id, id)).returning();
  return row;
}

export async function deleteBlogPostById(id: string, executor: Executor = db): Promise<void> {
  await executor.delete(blogPost).where(eq(blogPost.id, id));
}

/** A post with its author's name, for the edit page. */
export async function findBlogPostById(id: string, executor: Executor = db) {
  return executor.query.blogPost.findFirst({
    where: eq(blogPost.id, id),
    with: { author: { columns: { name: true } } }
  });
}

export type BlogPostDetail = NonNullable<Awaited<ReturnType<typeof findBlogPostById>>>;

export async function findBlogPostForUpdate(
  id: string,
  tx: Transaction
): Promise<BlogPost | undefined> {
  const [row] = await tx.select().from(blogPost).where(eq(blogPost.id, id)).for("update");
  return row;
}

/** Newest edits first, so drafts in progress are at the top. */
export async function listBlogPosts(
  { q, status, page }: ListQuery,
  executor: Executor = db
): Promise<Page<BlogPostListItem>> {
  const filters: SQL[] = [];
  if (q) filters.push(ilike(blogPost.title, containsPattern(q)));
  if (status) filters.push(eq(blogPost.status, status));
  const where = and(...filters);

  const [items, total] = await Promise.all([
    executor
      .select({
        id: blogPost.id,
        title: blogPost.title,
        slug: blogPost.slug,
        status: blogPost.status,
        publishedAt: blogPost.publishedAt,
        updatedAt: blogPost.updatedAt,
        speciality: speciality.name,
        author: user.name
      })
      .from(blogPost)
      .leftJoin(speciality, eq(speciality.id, blogPost.specialityId))
      .leftJoin(user, eq(user.id, blogPost.authorId))
      .where(where)
      .orderBy(desc(blogPost.updatedAt))
      .limit(PAGE_SIZE)
      .offset((page - 1) * PAGE_SIZE),
    executor.$count(blogPost, where)
  ]);

  return { items, total, page, pageSize: PAGE_SIZE };
}
