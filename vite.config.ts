import { enhancedImages } from "@sveltejs/enhanced-img";
import tailwindcss from "@tailwindcss/vite";
import adapter from "@sveltejs/adapter-bun";
import { sveltekit } from "@sveltejs/kit/vite";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [
    enhancedImages(),
    tailwindcss(),
    sveltekit({
      compilerOptions: {
        // Force runes mode for the project, except for libraries. Can be removed in svelte 6.
        runes: ({ filename }) =>
          filename.split(/[/\\]/).includes("node_modules") ? undefined : true
      },
      adapter: adapter(),
      csp: {
        // nonces for SSR pages, hashes for prerendered pages
        mode: "auto",
        directives: {
          "default-src": ["self"],
          "script-src": ["self"],
          // Svelte transitions and UI libraries inject inline styles.
          "style-src": ["self", "unsafe-inline"],
          "img-src": ["self", "data:", "blob:"],
          "font-src": ["self"],
          "connect-src": ["self"],
          "frame-src": ["none"],
          "frame-ancestors": ["none"],
          "form-action": ["self"],
          "base-uri": ["self"],
          "object-src": ["none"]
        }
      }
    })
  ]
});
