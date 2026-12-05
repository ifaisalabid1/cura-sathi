import type { Extensions } from "@tiptap/core";
import Image from "@tiptap/extension-image";
import StarterKit from "@tiptap/starter-kit";

/**
 * What a rich-text document may contain. The admin editor and the server use this
 * same list, so the server accepts exactly what staff can write.
 */
export const richTextExtensions: Extensions = [
  StarterKit.configure({
    // The page title is the only <h1>.
    heading: { levels: [2, 3, 4] },
    code: false,
    codeBlock: false,
    link: { openOnClick: false, defaultProtocol: "https" }
  }),
  Image
];
