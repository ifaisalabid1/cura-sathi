import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

// Builds the stylesheets and scripts into the Go assets package, which embeds
// them in the server binary. Admin and public pages have separate entries, so
// neither ever loads the other's code.
export default defineConfig({
  plugins: [tailwindcss()],
  publicDir: false,
  build: {
    outDir: "internal/assets/static/dist",
    emptyOutDir: true,
    manifest: true,
    // Never inline files as data: addresses, which the Content-Security-Policy
    // blocks for fonts.
    assetsInlineLimit: 0,
    rolldownOptions: {
      input: [
        "web/admin/admin.css",
        "web/admin/admin.js",
        "web/public/public.css",
        "web/public/public.js",
      ],
    },
  },
});
