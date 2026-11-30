// HTML escaping for the pages and mails this template renders. A leading
// underscore keeps this file out of the Pages route table — it is imported,
// never served.
//
// The function below is a word-for-word copy of the one in
// workers/newsletter-ui/src/render-entities.ts, which the campaign frame
// (_layout.ts, a copy of render-layout.ts) is written against; the guard in
// workers/newsletter-ui/test/layout-copies.test.ts fails when they drift.

// escapeHtml makes any string safe as text content and as a double- or
// single-quoted attribute value.
export function escapeHtml(s: string): string {
  return s.replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c] as string);
}
