import { z } from "zod";
import { ADMIN, isWithin } from "#lib/admin-paths.ts";

/** Stands in for this site's origin while parsing, so the check works the same everywhere. */
const PLACEHOLDER_ORIGIN = "http://site.invalid";

/**
 * A path on this site, written as browsers request it: `/old page` becomes `/old%20page`.
 * `undefined` for anything else, including paths with `?…` or `#…`: redirects match the
 * path alone and pass the visitor's query string on.
 */
function sitePath(value: string): string | undefined {
  if (!value.startsWith("/") || value.startsWith("//")) return undefined;

  const url = URL.parse(value, PLACEHOLDER_ORIGIN);
  if (!url || url.origin !== PLACEHOLDER_ORIGIN || url.search || url.hash) return undefined;

  return url.pathname;
}

/** Text with a message for when it's missing, as a new form sends nothing for it. */
const pathText = (required: string) =>
  z.string(required).trim().min(1, required).max(500, "Use at most 500 characters.");

export const redirectInput = z
  .object({
    fromPath: pathText("Enter the old address, e.g. /old-page.").transform((value, ctx) => {
      const path = sitePath(value);
      if (!path) {
        ctx.addIssue({ code: "custom", message: "Start with / and leave out ? and #." });
      } else if (path === "/") {
        ctx.addIssue({ code: "custom", message: "The home page can't be redirected." });
      } else if (isWithin(path, ADMIN)) {
        ctx.addIssue({ code: "custom", message: "Admin pages can't be redirected." });
      } else {
        return path;
      }
      return z.NEVER;
    }),
    /** A path on this site, or a full address on another one. */
    toPath: pathText("Enter the new address, e.g. /new-page.").transform((value, ctx) => {
      const path = value.startsWith("/") ? sitePath(value) : undefined;
      if (path) return path;

      const url = value.startsWith("/") ? null : URL.parse(value);
      if (url?.protocol === "https:" && !url.search && !url.hash) return url.href;

      ctx.addIssue({
        code: "custom",
        message:
          "Enter a path on this site, e.g. /new-page, or a full https:// address, without ? or #."
      });
      return z.NEVER;
    }),
    /** The codes `redirect_status_code` allows. See `REDIRECT_TYPES` for what each means. */
    statusCode: z.literal([301, 302, 307, 308], "Choose a type.").default(301)
  })
  // Blank fields already have their own message.
  .refine(({ fromPath, toPath }) => !fromPath || fromPath !== toPath, {
    message: "Point it to a different address.",
    path: ["toPath"]
  });

export type RedirectInput = z.output<typeof redirectInput>;
