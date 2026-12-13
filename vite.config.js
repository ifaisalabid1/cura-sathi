import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

// Builds the admin stylesheet and script into the Go assets package, which
// embeds them in the server binary. Public pages get their own entries later.
export default defineConfig({
  plugins: [tailwindcss()],
  publicDir: false,
  build: {
    outDir: "internal/assets/static/dist",
    emptyOutDir: true,
    manifest: true,
    rolldownOptions: {
      input: ["web/admin/admin.css", "web/admin/admin.js"],
    },
  },
});
