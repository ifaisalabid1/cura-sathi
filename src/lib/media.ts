import { PUBLIC_MEDIA_ORIGIN, PUBLIC_MEDIA_RESIZING } from "$app/env/public";

export type ImageOptions = {
  width?: number;
  height?: number;
  /** https://developers.cloudflare.com/images/transform-images/transform-via-url/#fit */
  fit?: "scale-down" | "contain" | "cover" | "crop" | "pad";
  quality?: number;
};

/** A public image exactly as uploaded. */
export function mediaFileUrl(key: string): string {
  return `${PUBLIC_MEDIA_ORIGIN}/${key}`;
}

/**
 * Cloudflare Images transformation URL for a public R2 object. `format=auto`
 * serves AVIF or WebP to browsers that support them. Until resizing is on (see
 * `PUBLIC_MEDIA_RESIZING`), the file as uploaded.
 */
export function imageUrl(key: string, { width, height, fit, quality = 80 }: ImageOptions = {}) {
  if (!PUBLIC_MEDIA_RESIZING) return mediaFileUrl(key);

  const options = [
    "format=auto",
    `quality=${quality}`,
    width && `width=${width}`,
    height && `height=${height}`,
    fit && `fit=${fit}`
  ].filter(Boolean);

  return `${PUBLIC_MEDIA_ORIGIN}/cdn-cgi/image/${options.join(",")}/${key}`;
}

const DEFAULT_WIDTHS = [320, 640, 960, 1280, 1920];

/**
 * `srcset` for responsive `<img>` tags; pair it with a `sizes` attribute. `undefined`
 * until resizing is on: every width would be the same file.
 */
export function imageSrcset(
  key: string,
  options: Omit<ImageOptions, "width"> = {},
  widths = DEFAULT_WIDTHS
): string | undefined {
  if (!PUBLIC_MEDIA_RESIZING) return undefined;

  return widths.map((width) => `${imageUrl(key, { ...options, width })} ${width}w`).join(", ");
}
