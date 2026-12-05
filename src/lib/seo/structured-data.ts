import type { BreadcrumbList, FAQPage, Graph, Organization, Thing, WebSite } from "schema-dts";
import { SITE_NAME } from "./site.ts";

/** An absolute URL on this site, e.g. for `@id` and `url` values. */
export function absoluteUrl(origin: string, path: string): string {
  return new URL(path, origin).href;
}

const organizationId = (origin: string) => `${origin}/#organization`;

/** Who runs the site. Other entities point to it by `@id`. Put it on the home page. */
export function organization(
  origin: string,
  details: { logo?: string; email?: string; telephone?: string; sameAs?: string[] } = {}
): Organization {
  return {
    "@type": "Organization",
    "@id": organizationId(origin),
    name: SITE_NAME,
    url: absoluteUrl(origin, "/"),
    ...details
  };
}

/** The site itself, published by the organization. Put it on the home page. */
export function website(origin: string): WebSite {
  return {
    "@type": "WebSite",
    "@id": `${origin}/#website`,
    name: SITE_NAME,
    url: absoluteUrl(origin, "/"),
    inLanguage: "en",
    publisher: { "@id": organizationId(origin) }
  };
}

/** The trail from the home page to the current page, e.g. Home › Treatments › Knee Replacement. */
export function breadcrumbs(
  origin: string,
  trail: { name: string; path: string }[]
): BreadcrumbList {
  return {
    "@type": "BreadcrumbList",
    itemListElement: trail.map(({ name, path }, index) => ({
      "@type": "ListItem",
      position: index + 1,
      name,
      item: absoluteUrl(origin, path)
    }))
  };
}

/** The questions and answers shown on the page, in the same order. */
export function faqPage(faqs: { question: string; answer: string }[]): FAQPage {
  return {
    "@type": "FAQPage",
    mainEntity: faqs.map(({ question, answer }) => ({
      "@type": "Question",
      name: question,
      acceptedAnswer: { "@type": "Answer", text: answer }
    }))
  };
}

/**
 * A `<script type="application/ld+json">` tag holding every item as one graph.
 * `<` is escaped, so no value (e.g. a title containing `</script>`) can end the tag early.
 */
export function jsonLdScript(items: Thing[]): string {
  const graph: Graph = { "@context": "https://schema.org", "@graph": items };
  const json = JSON.stringify(graph).replace(/</g, "\\u003c");

  return `<script type="application/ld+json">${json}</script>`;
}
