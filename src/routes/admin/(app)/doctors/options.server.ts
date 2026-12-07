import { toSelectOptions } from "#lib/publishing.ts";
import { getHospitalOptions } from "#lib/server/modules/hospital/service.ts";
import { getSpecialityOptions } from "#lib/server/modules/speciality/service.ts";

/**
 * Languages offered while typing: those of the patients Bondhu Care serves most.
 * Others can be typed.
 */
const LANGUAGES = ["English", "Hindi", "Bengali", "Arabic", "Urdu", "Russian", "French"];

/** The choices the doctor forms offer. Drafts are marked as such. */
export async function doctorFormOptions() {
  const [specialities, hospitals] = await Promise.all([
    getSpecialityOptions(),
    getHospitalOptions()
  ]);

  return {
    specialities: toSelectOptions(specialities),
    hospitals: toSelectOptions(hospitals.map((h) => ({ ...h, name: `${h.name}, ${h.city}` }))),
    languages: LANGUAGES
  };
}

export type DoctorFormOptions = Awaited<ReturnType<typeof doctorFormOptions>>;
