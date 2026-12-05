import type { Component } from "svelte";
import { render } from "svelte/server";

export type EmailContent = {
  subject: string;
  html: string;
  text: string;
};

/** Converts our simple email markup to a readable plain-text alternative. */
function toPlainText(html: string): string {
  return html
    .replace(/<(head|style)[\s\S]*?<\/\1>/gi, "")
    .replace(/<a\s[^>]*href="([^"]+)"[^>]*>([\s\S]*?)<\/a>/gi, "$2 ($1)")
    .replace(/<br\s*\/?>/gi, "\n")
    .replace(/<\/(p|div|h[1-6]|tr|table)>/gi, "\n\n")
    .replace(/<li[^>]*>/gi, "• ")
    .replace(/<\/li>/gi, "\n")
    .replace(/<[^>]+>/g, "")
    .replace(/&nbsp;/g, " ")
    .replace(/&lt;/g, "<")
    .replace(/&gt;/g, ">")
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&amp;/g, "&")
    .replace(/[ \t]+/g, " ")
    .replace(/ *\n */g, "\n")
    .replace(/\n{3,}/g, "\n\n")
    .trim();
}

/**
 * Renders a Svelte email template to a complete HTML document plus a text part.
 * Svelte escapes every prop, so patient-supplied text can't inject markup.
 */
export async function renderEmail<Props extends Record<string, unknown>>(
  template: Component<Props>,
  props: Props,
  subject: string
): Promise<EmailContent> {
  const { body } = await render(template as Component<Record<string, unknown>>, { props });
  // Drop Svelte's hydration markers: emails are never hydrated.
  const content = body.replace(/<!--[\s\S]*?-->/g, "");

  const html = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light">
<title>${subject.replace(/[<>&"]/g, "")}</title>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;">${content}</body>
</html>`;

  return { subject, html, text: toPlainText(content) };
}
