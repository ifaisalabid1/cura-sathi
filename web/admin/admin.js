// The CSP build of Alpine runs without eval, so the Content-Security-Policy
// can stay strict. It allows only simple expressions in HTML attributes, so
// anything more lives in components registered here.
import Alpine from "@alpinejs/csp";
import "htmx.org";

// imagePicker keeps a form's cover image. The library opens in a dialog,
// loaded by htmx, and a click on an image fills the hidden image_id field.
Alpine.data("imagePicker", () => ({
  id: "",
  thumb: "",
  alt: "",

  init() {
    this.id = this.$el.dataset.imageId;
    this.thumb = this.$el.dataset.thumb;
    this.alt = this.$el.dataset.alt;
  },

  get empty() {
    return this.id === "";
  },

  open() {
    this.$refs.dialog.showModal();
  },

  close() {
    this.$refs.dialog.close();
  },

  pick(event) {
    const image = event.currentTarget.dataset;
    this.id = image.id;
    this.thumb = image.thumb;
    this.alt = image.alt;
    this.close();
  },

  clear() {
    this.id = "";
    this.thumb = "";
    this.alt = "";
  },
}));

// richText turns the page-text textarea into a rich-text editor. The editor is
// large, so it is fetched only on pages that have one.
Alpine.data("richText", () => {
  // Kept out of the component's data: Alpine wraps data in proxies, which
  // break the editor's transactions.
  let editor;

  return {
    ready: false,
    pressed: {},
    inTable: false,

    async init() {
      const { createEditor } = await import("./editor.js");
      editor = createEditor(this.$refs.editor, this.$refs.source, (state) => {
        this.pressed = state.pressed;
        this.inTable = state.inTable;
      });
      this.ready = true;
    },

    destroy() {
      editor?.destroy();
    },

    run(event) {
      editor.run(event.currentTarget.dataset.command);
    },

    link() {
      editor.link();
    },

    open() {
      this.$refs.dialog.showModal();
    },

    close() {
      this.$refs.dialog.close();
    },

    // pick inserts an image from the library where the cursor was. The dialog
    // closes first, so the editor can take the focus back.
    pick(event) {
      this.close();
      editor.insertImage(event.currentTarget.dataset);
    },
  };
});

window.Alpine = Alpine;
Alpine.start();
