/** The search-result fields every public page's form has (see `seoFields` on the server). */
export type SeoFormData = {
  metaTitle?: string | null;
  metaDescription?: string | null;
};

/** A hint under a length-limited field, e.g. "42 of 70 characters." */
export function characterCount(value: string | null | undefined, max: number): string {
  return `${value?.length ?? 0} of ${max} characters.`;
}
