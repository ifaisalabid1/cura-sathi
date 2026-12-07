import { toSelectOptions } from "#lib/publishing.ts";
import { getCityOptions } from "#lib/server/modules/city/service.ts";
import { getSpecialityOptions } from "#lib/server/modules/speciality/service.ts";
import { getTreatmentOptions } from "#lib/server/modules/treatment/service.ts";

/** Accreditations Indian hospitals commonly hold, offered while typing. Others can be typed. */
const ACCREDITATIONS = ["JCI", "NABH", "NABL"];

/** The choices the hospital forms offer. Drafts are marked as such. */
export async function hospitalFormOptions() {
  const [cities, specialities, treatments] = await Promise.all([
    getCityOptions(),
    getSpecialityOptions(),
    getTreatmentOptions()
  ]);

  // Treatments are listed under their speciality, with specialities in their own order.
  const position = new Map(specialities.map(({ id }, index) => [id, index]));
  const specialityName = new Map(specialities.map(({ id, name }) => [id, name]));
  const grouped = treatments
    .map((treatment) => ({ ...treatment, group: specialityName.get(treatment.specialityId) }))
    .toSorted((a, b) => (position.get(a.specialityId) ?? 0) - (position.get(b.specialityId) ?? 0));

  return {
    cities: toSelectOptions(cities),
    specialities: toSelectOptions(specialities),
    treatments: toSelectOptions(grouped),
    accreditations: ACCREDITATIONS
  };
}

export type HospitalFormOptions = Awaited<ReturnType<typeof hospitalFormOptions>>;
