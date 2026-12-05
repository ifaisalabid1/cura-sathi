import { enhancedImages } from "@sveltejs/enhanced-img";
import tailwindcss from "@tailwindcss/vite";
import adapter from "@sveltejs/adapter-bun";
import { sveltekit } from "@sveltejs/kit/vite";
import { defineConfig, loadEnv } from "vite";

export default defineConfig(({ mode }) => {
  // `.env` isn't in `process.env` while this file runs: load it (real env vars win).
  const env = loadEnv(mode, process.cwd(), "");
  const mediaOrigin = env.PUBLIC_MEDIA_ORIGIN as `https://${string}.${string}` | undefined;

  return {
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
        paths: {
          // Canonical and Open Graph URLs use this, including on prerendered pages.
          origin: env.ORIGIN
        },
        csp: {
          // nonces for SSR pages, hashes for prerendered pages
          mode: "auto",
          directives: {
            "default-src": ["self"],
            "script-src": ["self"],
            // Svelte transitions and UI libraries inject inline styles.
            "style-src": ["self", "unsafe-inline"],
            "img-src": ["self", "data:", "blob:", ...(mediaOrigin ? [mediaOrigin] : [])],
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
  };
});
