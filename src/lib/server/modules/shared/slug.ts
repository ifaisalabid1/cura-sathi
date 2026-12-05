import slugify from "@sindresorhus/slugify";
import { isUniqueViolation } from "#lib/server/db/errors.ts";
import { ValidationError } from "#lib/server/errors.ts";

/** The slug to save: the one entered, or one made from the name. */
export function slugFor(name: string, entered: string): string {
  const slug = entered || slugify(name).slice(0, 100).replace(/-+$/, "");
  if (!slug) throw new ValidationError("Enter a slug for this name.", "slug");

  return slug;
}

/** Rethrows a duplicate-slug database error as a message for the slug field. */
export function rethrowSlugTaken(err: unknown, constraint: string): never {
  if (isUniqueViolation(err, constraint)) {
    throw new ValidationError("This slug is already in use. Choose another.", "slug");
  }
  throw err;
}
