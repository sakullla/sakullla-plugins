export const UI_ASSETS = [
  "index.html",
  "i18n-dict.js",
  "catalog-icons.js",
  "console-ux.js",
  "editor.js",
  "compose-form.js",
  "views-resources.js",
  "views-automation.js",
  "views-notifications.js",
  "views-activity.js",
  "app-core.js",
  "app-authoring.js",
  "app-files.js",
  "app-detail.js",
  "app-backup.js",
  "app-logs.js",
  "app-ops-extra.js",
  "app-catalog.js",
  "app.js",
  "style.css",
  "style-workspace.css",
  "style-views.css",
  "style-console.css",
  "ui-kit.css",
  "ui-kit.js",
];

export const assetContentType = name => name.endsWith(".js") ? "text/javascript; charset=utf-8"
  : name.endsWith(".css") ? "text/css; charset=utf-8"
    : "text/html; charset=utf-8";

// The theme fixture may embed the page; image/script restrictions match the plugin.
export const FIXTURE_ASSET_CSP = "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'";
