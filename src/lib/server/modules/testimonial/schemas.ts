import { z } from "zod";
import { isSupportedCountry } from "../enquiry/phone.ts";
import { mediaId, optionalInt, sortOrder } from "../shared/fields.ts";

const YOUTUBE_HOSTS = new Set(["youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be"]);

function isYouTubeUrl(value: string): boolean {
  const url = URL.parse(value);
  return url?.protocol === "https:" && YOUTUBE_HOSTS.has(url.hostname);
}

export const testimonialInput = z.object({
  /** As the patient agreed to be named, e.g. "Rahim U." */
  patientName: z
    .string()
    .trim()
    .min(2, "Enter a name of at least 2 characters.")
    .max(100, "Use at most 100 characters."),
  countryCode: z
    .string()
    .trim()
    .toUpperCase()
    .refine((code) => !code || isSupportedCountry(code), "Choose a country.")
    .nullable()
    .default(null)
    .transform((code) => code || null),
  quote: z
    .string()
    .trim()
    .min(20, "Enter a story of at least 20 characters.")
    .max(1500, "Use at most 1500 characters."),
  rating: optionalInt(1, 5),
  photoId: mediaId,
  videoUrl: z
    .string()
    .trim()
    .max(300)
    .refine((url) => !url || isYouTubeUrl(url), "Use a YouTube link, e.g. https://youtu.be/…")
    .nullable()
    .default(null)
    .transform((url) => url || null),
  treatmentId: z.uuid().nullable().default(null),
  hospitalId: z.uuid().nullable().default(null),
  /** The patient agreed in writing to their story being published. */
  hasConsent: z.boolean().default(false),
  /** Shown on the home page. */
  featured: z.boolean().default(false),
  sortOrder
});

export type TestimonialInput = z.output<typeof testimonialInput>;
