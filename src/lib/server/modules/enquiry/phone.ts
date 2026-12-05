import {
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

const regionNames = new Intl.DisplayNames(["en"], { type: "region" });

/** `BD` → `Bangladesh`. */
export function countryName(code: string): string {
  return regionNames.of(code) ?? code;
}
