import { toSelectOptions } from "#lib/publishing.ts";
import { getCityOptions } from "#lib/server/modules/city/service.ts";

/** Accreditations Indian hospitals commonly hold, offered while typing. Others can be typed. */
const ACCREDITATIONS = ["JCI", "NABH", "NABL"];

/** The choices the hospital forms offer. Drafts are marked as such. */
export async function hospitalFormOptions() {
  const cities = await getCityOptions();

  return { cities: toSelectOptions(cities), accreditations: ACCREDITATIONS };
}

export type HospitalFormOptions = Awaited<ReturnType<typeof hospitalFormOptions>>;
