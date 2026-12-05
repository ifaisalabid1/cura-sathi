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

  const draft = (status: string) => (status === "published" ? "" : " (not published)");

  return {
    countries: countryOptions().map(({ code, name }) => ({ value: code, label: name })),
    treatments: treatments.map((t) => ({ value: t.id, label: t.name + draft(t.status) })),
    hospitals: hospitals.map((h) => ({
      value: h.id,
      label: `${h.name}, ${h.city}${draft(h.status)}`
    })),
    doctors: doctors.map((d) => ({ value: d.id, label: d.name + draft(d.status) }))
  };
}

export type EnquiryFormOptions = Awaited<ReturnType<typeof enquiryFormOptions>>;
