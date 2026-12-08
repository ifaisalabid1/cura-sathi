import { SvelteMap, SvelteSet } from "svelte/reactivity";
import { resolve } from "$app/paths";
import type { LibraryImage, LibraryPage } from "#lib/media-library.ts";

const ENDPOINT = resolve("/admin/(app)/media/images");

/** Images seen in this tab, by id: fields show them without asking the server again. */
const known = new SvelteMap<string, LibraryImage>();
/** Ids the library doesn't have any more, e.g. a deleted image. */
const missing = new SvelteSet<string>();

export function rememberImages(images: LibraryImage[]): void {
  for (const image of images) known.set(image.id, image);
}

export function knownImage(id: string): LibraryImage | undefined {
  return known.get(id);
}

export function isMissing(id: string): boolean {
  return missing.has(id);
}

/** Fetches the images among `ids` this tab hasn't seen yet. */
export async function loadImages(ids: string[]): Promise<void> {
  const wanted = ids.filter((id) => !known.has(id) && !missing.has(id));
  if (wanted.length === 0) return;

  const response = await fetch(`${ENDPOINT}?ids=${wanted.join(",")}`);
  if (!response.ok) throw new Error("The chosen images couldn't be loaded.");

  rememberImages((await response.json()) as LibraryImage[]);
  for (const id of wanted) if (!known.has(id)) missing.add(id);
}

/** A page of the library, newest first. The search matches alt text and file names. */
export async function searchImages(q: string, page: number): Promise<LibraryPage> {
  const response = await fetch(`${ENDPOINT}?q=${encodeURIComponent(q)}&page=${page}`);
  if (!response.ok) throw new Error("The media library couldn't be loaded.");

  const result = (await response.json()) as LibraryPage;
  rememberImages(result.items);
  return result;
}
