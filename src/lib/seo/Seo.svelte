<script lang="ts">
  import { page } from "$app/state";
  import { DEFAULT_DESCRIPTION, SITE_LOCALE, SITE_NAME } from "./site.ts";
  import { absoluteUrl } from "./structured-data.ts";

  type Props = {
    /** The page's own title; the site name is added after it. */
    title: string;
    description?: string | null;
    /** Canonical path when it isn't the current one, e.g. `/hospitals?page=2`. */
    path?: string;
    /** Link-preview image: an absolute URL, ideally 1200×630. */
    image?: { url: string; alt: string; width?: number; height?: number } | null;
    type?: "website" | "article";
    /** For articles: when first published and last changed. */
    publishedAt?: Date | null;
    modifiedAt?: Date | null;
    /** Keep this page out of search results (e.g. search results pages). */
    noindex?: boolean;
  };

  let {
    title,
    description,
    path,
    image,
    type = "website",
    publishedAt,
    modifiedAt,
    noindex = false
  }: Props = $props();

  const fullTitle = $derived(title === SITE_NAME ? title : `${title} | ${SITE_NAME}`);
  const summary = $derived(description || DEFAULT_DESCRIPTION);
  const canonical = $derived(absoluteUrl(page.url.origin, path ?? page.url.pathname));
</script>

<svelte:head>
  <title>{fullTitle}</title>
  <meta name="description" content={summary} />
  <link rel="canonical" href={canonical} />
  {#if noindex}
    <meta name="robots" content="noindex, follow" />
  {/if}

  <meta property="og:site_name" content={SITE_NAME} />
  <meta property="og:locale" content={SITE_LOCALE} />
  <meta property="og:type" content={type} />
  <meta property="og:title" content={title} />
  <meta property="og:description" content={summary} />
  <meta property="og:url" content={canonical} />
  {#if image}
    <meta property="og:image" content={image.url} />
    <meta property="og:image:alt" content={image.alt} />
    {#if image.width && image.height}
      <meta property="og:image:width" content={String(image.width)} />
      <meta property="og:image:height" content={String(image.height)} />
    {/if}
  {/if}
  {#if type === "article"}
    {#if publishedAt}
      <meta property="article:published_time" content={publishedAt.toISOString()} />
    {/if}
    {#if modifiedAt}
      <meta property="article:modified_time" content={modifiedAt.toISOString()} />
    {/if}
  {/if}
  <meta name="twitter:card" content={image ? "summary_large_image" : "summary"} />
</svelte:head>
