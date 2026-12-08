import { z } from "zod";

/** File types the library takes. The server also checks each file's real type. */
export const IMAGE_ACCEPT = "image/jpeg,image/png,image/webp,image/avif";

/** Describes the image to screen readers and search engines. Public images need it. */
const alt = z
  .string()
  .trim()
  .min(3, "Describe the image in a few words, e.g. “Apollo Hospital main entrance”.")
  .max(200, "Use at most 200 characters.");

export const uploadImageInput = z.object({
  file: z.file("Choose an image to upload."),
  alt
});

export const imageDetailsInput = z.object({ alt });

export type UploadImageInput = z.output<typeof uploadImageInput>;
export type ImageDetailsInput = z.output<typeof imageDetailsInput>;

/** What a page needs to show an image from the library, or to place it. */
export type LibraryImage = {
  id: string;
  key: string;
  alt: string | null;
  width: number | null;
  height: number | null;
};

export type LibraryPage = {
  items: LibraryImage[];
  total: number;
  page: number;
  pageSize: number;
};
