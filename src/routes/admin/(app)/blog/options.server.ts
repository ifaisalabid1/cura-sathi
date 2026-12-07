import { toSelectOptions } from "#lib/publishing.ts";
import { getDoctorOptions } from "#lib/server/modules/doctor/service.ts";
import { getSpecialityOptions } from "#lib/server/modules/speciality/service.ts";

/** The choices the blog post forms offer. Drafts are marked as such. */
export async function blogPostFormOptions() {
  const [specialities, doctors] = await Promise.all([getSpecialityOptions(), getDoctorOptions()]);

  return {
    specialities: toSelectOptions(specialities),
    doctors: toSelectOptions(doctors)
  };
}

export type BlogPostFormOptions = Awaited<ReturnType<typeof blogPostFormOptions>>;
