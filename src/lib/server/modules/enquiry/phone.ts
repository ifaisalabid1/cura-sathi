import { countryName } from "#lib/format.ts";
import {
  getCountries,
  isSupportedCountry,
  parsePhoneNumberFromString,
  type CountryCode
} from "libphonenumber-js/max";

export { isSupportedCountry };

/**
 * A phone number in E.164 form (`+8801712345678`), typed with or without the
 * country code, or `undefined` if it isn't a valid number. Uses the full metadata,
 * which checks number ranges per country, not only the length.
 */
export function toE164(phone: string, country: CountryCode): string | undefined {
  const parsed = parsePhoneNumberFromString(phone, country);
  return parsed?.isValid() ? parsed.number : undefined;
}

/** Every country a phone number can be checked for, by name, for country selects. */
export function countryOptions(): { code: string; name: string }[] {
  return getCountries()
    .map((code) => ({ code, name: countryName(code) }))
    .sort((a, b) => a.name.localeCompare(b.name, "en"));
}
