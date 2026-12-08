import { toSelectOptions } from "#lib/publishing.ts";
import { countryOptions } from "#lib/server/modules/enquiry/phone.ts";
import { getHospitalOptions } from "#lib/server/modules/hospital/service.ts";
import { getTreatmentOptions } from "#lib/server/modules/treatment/service.ts";

/** The choices the testimonial forms offer. Drafts are marked as such. */
export async function testimonialFormOptions() {
  const [treatments, hospitals] = await Promise.all([getTreatmentOptions(), getHospitalOptions()]);

  return {
    countries: countryOptions().map(({ code, name }) => ({ value: code, label: name })),
    treatments: toSelectOptions(treatments),
    hospitals: toSelectOptions(hospitals.map((h) => ({ ...h, name: `${h.name}, ${h.city}` })))
  };
}

export type TestimonialFormOptions = Awaited<ReturnType<typeof testimonialFormOptions>>;
