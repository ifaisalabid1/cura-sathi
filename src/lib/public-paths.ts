/**
 * Public URL of each kind of page. Slug changes store redirects built from these,
 * so changing a pattern here also needs redirects for every existing page.
 */
export const publicPath = {
  city: (slug: string) => `/cities/${slug}`,
  speciality: (slug: string) => `/specialities/${slug}`,
  treatment: (slug: string) => `/treatments/${slug}`,
  hospital: (slug: string) => `/hospitals/${slug}`,
  doctor: (slug: string) => `/doctors/${slug}`,
  blogPost: (slug: string) => `/blog/${slug}`
} as const;
