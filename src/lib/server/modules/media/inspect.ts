import { fileTypeFromBuffer } from "file-type";
import { imageSize } from "image-size";
import { ValidationError } from "#lib/server/errors.ts";

const MB = 1024 * 1024;

/** Formats Cloudflare Images can transform. SVG is excluded: it can carry scripts. */
const IMAGE_TYPES: Record<string, string> = {
  "image/jpeg": "jpg",
  "image/png": "png",
  "image/webp": "webp",
  "image/avif": "avif"
};

/** Patient reports: PDFs, and photos of paper reports taken on a phone. */
const DOCUMENT_TYPES: Record<string, string> = {
  ...IMAGE_TYPES,
  "application/pdf": "pdf",
  "image/heic": "heic"
};

const RULES = {
  image: { types: IMAGE_TYPES, maxBytes: 10 * MB, label: "JPEG, PNG, WebP or AVIF image" },
  document: { types: DOCUMENT_TYPES, maxBytes: 20 * MB, label: "PDF or photo" }
} as const;

export type FileKind = keyof typeof RULES;

export type InspectedFile = {
  bytes: Uint8Array;
  mimeType: string;
  extension: string;
  sizeBytes: number;
  width: number | null;
  height: number | null;
  originalName: string;
};

/**
 * Checks a file's real type from its bytes (the browser-sent type and file name
 * can be anything), enforces the size limit and reads image dimensions.
 */
export async function inspectFile(file: File, kind: FileKind): Promise<InspectedFile> {
  const rule = RULES[kind];

  if (file.size === 0) throw new ValidationError("The file is empty.");
  if (file.size > rule.maxBytes) {
    throw new ValidationError(`The file is larger than ${rule.maxBytes / MB} MB.`);
  }

  const bytes = new Uint8Array(await file.arrayBuffer());
  const detected = await fileTypeFromBuffer(bytes);
  const extension = detected && rule.types[detected.mime];

  if (!detected || !extension) throw new ValidationError(`Please upload a ${rule.label}.`);

  let width: number | null = null;
  let height: number | null = null;

  if (detected.mime.startsWith("image/")) {
    try {
      ({ width, height } = imageSize(bytes));
    } catch {
      if (kind === "image") throw new ValidationError("The image could not be read.");
    }
  }

  return {
    bytes,
    mimeType: detected.mime,
    extension,
    sizeBytes: bytes.byteLength,
    width,
    height,
    originalName: file.name
  };
}
