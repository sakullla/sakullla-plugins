export const UI_ASSETS = [
  "index.html",
  "i18n-dict.js",
  "editor.js",
  "compose-form.js",
  "views-resources.js",
  "views-automation.js",
  "views-activity.js",
  "app.js",
  "style.css",
  "style-views.css",
  "ui-kit.css",
  "ui-kit.js",
  "companion.js",
  "companion-idle.webp",
  "companion-blink.webp",
  "companion-wink.webp",
];

export const assetContentType = name => name.endsWith(".js") ? "text/javascript; charset=utf-8"
  : name.endsWith(".css") ? "text/css; charset=utf-8"
    : name.endsWith(".webp") ? "image/webp" : "text/html; charset=utf-8";

// The theme fixture may embed the page; image/script restrictions match the plugin.
export const FIXTURE_ASSET_CSP = "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'; img-src 'self' blob:";
