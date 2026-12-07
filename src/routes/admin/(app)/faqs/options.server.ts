import { toSelectOptions } from "#lib/publishing.ts";
import { getHospitalOptions } from "#lib/server/modules/hospital/service.ts";
import { getSpecialityOptions } from "#lib/server/modules/speciality/service.ts";
import { getTreatmentOptions } from "#lib/server/modules/treatment/service.ts";

/** The pages a question can be shown on. Drafts are marked as such. */
export async function faqFormOptions() {
  const [specialities, treatments, hospitals] = await Promise.all([
    getSpecialityOptions(),
    getTreatmentOptions(),
    getHospitalOptions()
  ]);

  return {
    specialities: toSelectOptions(specialities),
    treatments: toSelectOptions(treatments),
    hospitals: toSelectOptions(hospitals.map((h) => ({ ...h, name: `${h.name}, ${h.city}` })))
  };
}

export type FaqFormOptions = Awaited<ReturnType<typeof faqFormOptions>>;
