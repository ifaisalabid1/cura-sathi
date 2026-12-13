// The rich-text editor for page text. admin.js imports this file only on pages
// that have page text, as Tiptap is several times larger than everything else.
import { Editor } from "@tiptap/core";
import Image from "@tiptap/extension-image";
import { TableKit } from "@tiptap/extension-table";
import StarterKit from "@tiptap/starter-kit";

// Each toolbar button names one of these in its data-command attribute.
const commands = {
  heading: (chain) => chain.toggleHeading({ level: 2 }),
  subheading: (chain) => chain.toggleHeading({ level: 3 }),
  bold: (chain) => chain.toggleBold(),
  italic: (chain) => chain.toggleItalic(),
  bulletList: (chain) => chain.toggleBulletList(),
  orderedList: (chain) => chain.toggleOrderedList(),
  blockquote: (chain) => chain.toggleBlockquote(),
  table: (chain) =>
    chain.insertTable({ rows: 3, cols: 3, withHeaderRow: true }),
  addRow: (chain) => chain.addRowAfter(),
  deleteRow: (chain) => chain.deleteRow(),
  addColumn: (chain) => chain.addColumnAfter(),
  deleteColumn: (chain) => chain.deleteColumn(),
  deleteTable: (chain) => chain.deleteTable(),
  undo: (chain) => chain.undo(),
  redo: (chain) => chain.redo(),
};

// toggles tell whether each toggle button's style applies where the cursor is.
const toggles = {
  heading: (editor) => editor.isActive("heading", { level: 2 }),
  subheading: (editor) => editor.isActive("heading", { level: 3 }),
  bold: (editor) => editor.isActive("bold"),
  italic: (editor) => editor.isActive("italic"),
  link: (editor) => editor.isActive("link"),
  bulletList: (editor) => editor.isActive("bulletList"),
  orderedList: (editor) => editor.isActive("orderedList"),
  blockquote: (editor) => editor.isActive("blockquote"),
};

// toolbarState is what the toolbar shows for the cursor's position. pressed
// holds "true" or "false" for aria-pressed: Alpine compares an attribute with
// its new value loosely, so a boolean false would never replace an empty one.
function toolbarState(editor) {
  const pressed = {};
  for (const [name, applies] of Object.entries(toggles)) {
    pressed[name] = String(applies(editor));
  }

  return { pressed, inTable: editor.isActive("table") };
}

// withScheme adds https:// to an address typed as "example.com", which would
// otherwise link to a page of this site.
function withScheme(address) {
  if (
    address === "" ||
    /^[a-z][a-z0-9+.-]*:/i.test(address) ||
    /^[/#?]/.test(address)
  ) {
    return address;
  }

  return "https://" + address;
}

// withoutTrailingParagraphs drops the empty paragraph the editor keeps after a
// final table or list, so there is always somewhere to type.
function withoutTrailingParagraphs(html) {
  return html.replace(/(<p><\/p>)+$/, "");
}

// createEditor turns the textarea source into an editor shown in element. Each
// change is written back to the textarea, so the form posts the HTML as before.
// onChange receives toolbarState after every change of text or cursor.
export function createEditor(element, source, onChange) {
  const editor = new Editor({
    element,
    content: source.value,
    // The default CSS arrives as an inline style element, which the
    // Content-Security-Policy blocks. admin.css carries it instead.
    injectCSS: false,
    extensions: [
      StarterKit.configure({
        // Heading 1 belongs to the page template; 4 only keeps older text.
        heading: { levels: [2, 3, 4] },
        // The sanitiser removes code, so do not offer it.
        code: false,
        codeBlock: false,
        link: {
          openOnClick: false,
          // Public pages decide how links open.
          HTMLAttributes: { target: null, rel: null },
        },
      }),
      Image,
      TableKit.configure({ table: { resizable: false } }),
    ],
    editorProps: {
      attributes: editorAttributes(source),
    },
    onUpdate: ({ editor }) => {
      source.value = editor.isEmpty
        ? ""
        : withoutTrailingParagraphs(editor.getHTML());
    },
    onTransaction: ({ editor }) => {
      onChange(toolbarState(editor));
    },
  });

  onChange(toolbarState(editor));

  return {
    run(command) {
      commands[command](editor.chain().focus()).run();
    },

    link() {
      editLink(editor);
    },

    // insertImage adds an image from the library picker. Its width and height
    // keep the page from jumping while it loads.
    insertImage(image) {
      editor
        .chain()
        .focus()
        .setImage({
          src: image.src,
          alt: image.alt,
          width: image.width,
          height: image.height,
        })
        .run();
    },

    destroy() {
      editor.destroy();
    },
  };
}

// editorAttributes names the editor after the field's label and carries over
// the textarea's problem, if the server reported one.
function editorAttributes(source) {
  const attributes = {
    role: "textbox",
    "aria-multiline": "true",
    "aria-labelledby": source.id + "-label",
  };

  for (const name of ["aria-invalid", "aria-describedby"]) {
    if (source.hasAttribute(name)) {
      attributes[name] = source.getAttribute(name);
    }
  }

  return attributes;
}

// editLink adds, changes or removes the link at the cursor. With nothing
// selected, the address itself becomes the linked text.
function editLink(editor) {
  const current = editor.getAttributes("link").href ?? "";
  const answer = window.prompt(
    "Link address. Leave it empty to remove the link.",
    current,
  );
  if (answer === null) {
    return;
  }

  const href = withScheme(answer.trim());
  if (href === "") {
    editor.chain().focus().extendMarkRange("link").unsetLink().run();
    return;
  }

  if (!editor.can().setLink({ href })) {
    window.alert(
      "That address cannot be linked to. Use one starting with https://, mailto: or tel:.",
    );
    return;
  }

  const chain = editor.chain().focus().extendMarkRange("link");
  if (editor.state.selection.empty && !editor.isActive("link")) {
    chain
      .insertContent({
        type: "text",
        text: href,
        marks: [{ type: "link", attrs: { href } }],
      })
      .run();
  } else {
    chain.setLink({ href }).run();
  }
}
