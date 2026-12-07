import { toSelectOptions } from "#lib/publishing.ts";
import { getDoctorOptions } from "#lib/server/modules/doctor/service.ts";
import { countryOptions } from "#lib/server/modules/enquiry/phone.ts";
import { getHospitalOptions } from "#lib/server/modules/hospital/service.ts";
import { getTreatmentOptions } from "#lib/server/modules/treatment/service.ts";

/** The choices the enquiry forms offer, shaped for selects. Drafts are marked as such. */
export async function enquiryFormOptions() {
  const [treatments, hospitals, doctors] = await Promise.all([
    getTreatmentOptions(),
    getHospitalOptions(),
    getDoctorOptions()
  ]);

  return {
    countries: countryOptions().map(({ code, name }) => ({ value: code, label: name })),
    treatments: toSelectOptions(treatments),
    hospitals: toSelectOptions(hospitals.map((h) => ({ ...h, name: `${h.name}, ${h.city}` }))),
    doctors: toSelectOptions(doctors)
  };
}

export type EnquiryFormOptions = Awaited<ReturnType<typeof enquiryFormOptions>>;
