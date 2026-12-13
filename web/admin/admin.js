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

window.Alpine = Alpine;
Alpine.start();
