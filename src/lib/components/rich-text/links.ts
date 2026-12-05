/** What the server accepts in a link (see `#lib/server/rich-text.ts`). */
const ALLOWED = /^(https?:\/\/|mailto:|tel:|\/(?!\/)|#)/i;

/** Already has a scheme such as `https:` or `javascript:`. */
const HAS_SCHEME = /^[a-z][a-z0-9+.-]*:/i;

/**
 * A link as staff typed it, ready to save, or `null` if the server would refuse it.
 * `example.com` becomes `https://example.com`; paths, anchors, `mailto:` and `tel:` stay.
 */
export function linkHref(input: string): string | null {
  const href = input.trim();
  if (!href) return null;

  const full = HAS_SCHEME.test(href) || /^[/#]/.test(href) ? href : `https://${href}`;
  return ALLOWED.test(full) ? full : null;
}
