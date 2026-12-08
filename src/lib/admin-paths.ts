/** `true` for `base` itself and anything below it, but not for `/admin-foo` when base is `/admin`. */
export function isWithin(pathname: string, base: string): boolean {
  return pathname === base || pathname.startsWith(`${base}/`);
}

export const ADMIN = "/admin";
export const ADMIN_LOGIN = "/admin/login";
export const ADMIN_TWO_FACTOR_SETUP = "/admin/two-factor/setup";
export const ADMIN_PASSWORD_RESET = "/admin/password-reset";

export const ADMIN_ENQUIRIES = "/admin/enquiries";
export const ADMIN_SPECIALITIES = "/admin/specialities";
export const ADMIN_TREATMENTS = "/admin/treatments";
export const ADMIN_CITIES = "/admin/cities";
export const ADMIN_HOSPITALS = "/admin/hospitals";
export const ADMIN_DOCTORS = "/admin/doctors";
export const ADMIN_BLOG = "/admin/blog";
export const ADMIN_FAQS = "/admin/faqs";
export const ADMIN_TESTIMONIALS = "/admin/testimonials";
export const ADMIN_REDIRECTS = "/admin/redirects";
export const ADMIN_STAFF = "/admin/staff";
export const ADMIN_MEDIA = "/admin/media";

/** Stands in for this site's origin while parsing, so the check works the same everywhere. */
const PLACEHOLDER_ORIGIN = "http://admin.invalid";

/**
 * Where to go after signing in. Anyone can put a `redirectTo` in a link, so only admin
 * pages on this site are accepted: `//evil.com`, `/\evil.com` and `https://…` fall back
 * to the dashboard.
 */
export function safeRedirectTo(redirectTo: string | null): string {
  const url = redirectTo ? URL.parse(redirectTo, PLACEHOLDER_ORIGIN) : null;

  if (
    !url ||
    url.origin !== PLACEHOLDER_ORIGIN ||
    !isWithin(url.pathname, ADMIN) ||
    isWithin(url.pathname, ADMIN_LOGIN)
  ) {
    return ADMIN;
  }

  return url.pathname + url.search + url.hash;
}
