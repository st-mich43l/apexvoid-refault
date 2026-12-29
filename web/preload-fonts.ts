import type { Plugin } from "vite";

// The two files an English page needs at once. Without this they arrive after the
// text is drawn, and headings that wrap differently move the page.
const FONTS = /(archivo-latin-wdth-normal|commit-mono-latin-400-normal)-[\w-]+\.woff2$/;

export function preloadFonts(): Plugin {
  return {
    name: "preload-fonts",
    transformIndexHtml: {
      order: "post",
      handler: (_, { bundle }) =>
        Object.keys(bundle ?? {})
          .filter((file) => FONTS.test(file))
          .map((file) => ({ tag: "link", attrs: { rel: "preload", as: "font", type: "font/woff2", href: `/${file}`, crossorigin: true }, injectTo: "head" })),
    },
  };
}
