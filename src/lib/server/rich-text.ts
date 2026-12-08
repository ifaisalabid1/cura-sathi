import { getSchema, type JSONContent } from "@tiptap/core";
import { generateHTML } from "@tiptap/html/server";
import { Node } from "@tiptap/pm/model";
import sanitizeHtml from "sanitize-html";
import { ORIGIN } from "$app/env/private";
import { PUBLIC_MEDIA_ORIGIN } from "$app/env/public";
import { imageSrcset, imageUrl } from "#lib/media.ts";
import { richTextExtensions } from "#lib/rich-text.ts";

const schema = getSchema(richTextExtensions);

/** About 40,000 words: far more than any page needs. */
const MAX_JSON_LENGTH = 400_000;

/** Images inside content must come from the media library. */
const IMAGE_PREFIX = `${PUBLIC_MEDIA_ORIGIN}/images/`;

const LINK_PROTOCOLS = new Set(["http:", "https:", "mailto:", "tel:"]);

/** Content images fill the text column: full width on phones, at most 720px wide. */
const CONTENT_IMAGE_SIZES = "(min-width: 768px) 720px, 100vw";

/** A document the editor should not have produced. The message is shown to staff. */
export class InvalidRichText extends Error {}

function isAllowedLink(href: unknown): boolean {
  if (typeof href !== "string") return false;
  // Same-site paths and anchors, but not protocol-relative `//host` links.
  if (href.startsWith("#") || (href.startsWith("/") && !href.startsWith("//"))) return true;

  const url = URL.parse(href);
  return url !== null && LINK_PROTOCOLS.has(url.protocol);
}

function checkNode(node: Node): void {
  if (node.type.name === "image") {
    const { src, alt } = node.attrs;
    if (typeof src !== "string" || !src.startsWith(IMAGE_PREFIX)) {
      throw new InvalidRichText("Insert images from the media library.");
    }
    if (typeof alt !== "string" || !alt.trim()) {
      throw new InvalidRichText(
        "Add alt text to every image. It describes the image to screen readers and search engines."
      );
    }
  }

  for (const mark of node.marks) {
    if (mark.type.name === "link" && !isAllowedLink(mark.attrs.href)) {
      throw new InvalidRichText(
        `This link isn't allowed: ${String(mark.attrs.href)}. Use a web address, a page path, mailto: or tel:.`
      );
    }
  }
}

/**
 * Checks a document from the editor and returns it in canonical form, or `null` when
 * it has no text or images. Throws `InvalidRichText` when the document is refused.
 */
export function normaliseRichText(json: unknown): JSONContent | null {
  if (JSON.stringify(json).length > MAX_JSON_LENGTH) {
    throw new InvalidRichText("This content is too long. Split it into shorter pages.");
  }

  let doc: Node;
  try {
    doc = Node.fromJSON(schema, json);
    doc.check();
  } catch {
    throw new InvalidRichText("This content could not be read. Reload the page and try again.");
  }
  if (doc.type !== schema.topNodeType) {
    throw new InvalidRichText("This content could not be read. Reload the page and try again.");
  }

  let hasImage = false;
  doc.descendants((node) => {
    checkNode(node);
    if (node.type.name === "image") hasImage = true;
  });

  if (!hasImage && !doc.textContent.trim()) return null;

  return doc.toJSON() as JSONContent;
}

/** Same-site links stay in the tab; links to other sites open a new one. */
const linkTransform: sanitizeHtml.Transformer = (tagName, { href = "" }) => {
  // Tiptap blanks a link it refuses: keep the text, drop the link.
  if (!href) return { tagName, attribs: {} };

  const url = URL.parse(href, ORIGIN);
  const attribs: sanitizeHtml.Attributes = { href };

  if (url?.origin === ORIGIN) {
    // Write site links as paths, so they work on every environment.
    if (!href.startsWith("#")) attribs.href = url.pathname + url.search + url.hash;
  } else if (url?.protocol === "http:" || url?.protocol === "https:") {
    attribs.target = "_blank";
    attribs.rel = "noopener noreferrer";
  }

  return { tagName, attribs };
};

/** Serves content images through Cloudflare Images in the size each screen needs. */
const imageTransform: sanitizeHtml.Transformer = (tagName, attribs) => {
  if (!attribs.src?.startsWith(IMAGE_PREFIX)) return { tagName, attribs: {} };

  const key = attribs.src.slice(PUBLIC_MEDIA_ORIGIN.length + 1);
  const srcset = imageSrcset(key);
  return {
    tagName,
    attribs: {
      ...attribs,
      src: imageUrl(key, { width: 1280 }),
      ...(srcset && { srcset, sizes: CONTENT_IMAGE_SIZES }),
      loading: "lazy",
      decoding: "async"
    }
  };
};

/** Exactly what the editor can produce; everything else is removed. */
const sanitizeOptions: sanitizeHtml.IOptions = {
  allowedTags: [
    "p",
    "br",
    "h2",
    "h3",
    "h4",
    "strong",
    "em",
    "u",
    "s",
    "a",
    "ul",
    "ol",
    "li",
    "blockquote",
    "hr",
    "img"
  ],
  allowedAttributes: {
    a: ["href", "target", "rel"],
    ol: ["start"],
    img: ["src", "srcset", "sizes", "alt", "title", "width", "height", "loading", "decoding"]
  },
  allowedSchemes: ["http", "https", "mailto", "tel"],
  allowedSchemesByTag: { img: ["http", "https"] },
  allowProtocolRelative: false,
  transformTags: { a: linkTransform, img: imageTransform },
  exclusiveFilter: (frame) => frame.tag === "img" && !frame.attribs.src
};

/** Sanitised HTML for a document that `normaliseRichText` accepted. */
export function renderRichText(content: JSONContent): string {
  return sanitizeHtml(generateHTML(content, richTextExtensions), sanitizeOptions);
}

/** Adds the rendered `contentHtml` column to a record's values. */
export function withContentHtml<T extends { content: JSONContent | null }>(
  values: T
): T & { contentHtml: string | null } {
  return { ...values, contentHtml: values.content && renderRichText(values.content) };
}
