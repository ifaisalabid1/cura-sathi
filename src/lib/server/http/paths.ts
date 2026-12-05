/** `true` for `base` itself and anything below it, but not for `/admin-foo` when base is `/admin`. */
export function isWithin(pathname: string, base: string): boolean {
  return pathname === base || pathname.startsWith(`${base}/`);
}

export const ADMIN = "/admin";
export const ADMIN_LOGIN = "/admin/login";
export const ADMIN_TWO_FACTOR_SETUP = "/admin/two-factor/setup";

export const ADMIN_ENQUIRIES = "/admin/enquiries";
