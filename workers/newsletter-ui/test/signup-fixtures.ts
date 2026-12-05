// Fixtures for the sign-up path preview (#494): the key both workers share and
// an answer of the `newsletter` template's GET /api/newsletter/preview, small
// but of the real shape (signup-contract.test.ts holds the shape to the
// template's own answer).

export const KEY = "k".repeat(40);
export const SITE = "https://example.com";
export const PAGE_CSP = "default-src 'none'; style-src 'unsafe-inline'; img-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'";

const DARK = "@media (prefers-color-scheme:dark){:root{--bg:#202124}}";
const pageHTML = (body: string) => `<!doctype html><html lang="pl"><head><style>:root{--bg:#fff}${DARK}</style></head><body>${body}</body></html>`;

export const PREVIEW = {
  language: "pl",
  languages: ["en", "pl"],
  texts: { path: "/newsletter-mails.json", used: true, refused: null },
  contrast: [],
  warnings: [],
  confirmOnOpen: false,
  doubleOptIn: true,
  imgSrc: null,
  checks: { confirmWithoutAsk: ["pl"], buttonMismatch: [{ language: "pl", mail: "Potwierdzam", page: "Potwierdź" }] },
  steps: [
    {
      id: "confirmMail",
      kind: "mail",
      sent: true,
      subject: "Potwierdź zapis",
      text: `Kliknij: ${SITE}/api/newsletter/confirm?token=preview-not-a-subscriber-token`,
      html: `<!doctype html><html><head><style>.nl-bg{background:#fff}${DARK}</style></head><body class="nl-bg"><a href="${SITE}/api/newsletter/confirm?token=preview-not-a-subscriber-token">Potwierdzam</a></body></html>`,
      headers: {},
    },
    { id: "confirmAsk", kind: "page", status: 200, csp: PAGE_CSP, html: pageHTML('<form method="post"><button>Potwierdź</button></form>') },
    { id: "confirmed", kind: "page", status: 200, csp: PAGE_CSP, html: pageHTML("<h1>Gotowe</h1>") },
    { id: "welcomeMail", kind: "mail", sent: true, subject: "Witaj", text: "Dzień dobry", html: null, headers: { "List-Unsubscribe": `<${SITE}/api/newsletter/unsubscribe?token=preview-not-a-subscriber-token>` } },
    { id: "unsubscribeAsk", kind: "page", status: 200, csp: PAGE_CSP, html: pageHTML('<form method="post"><button>Wypisz</button></form>') },
    { id: "unsubscribed", kind: "page", status: 200, csp: PAGE_CSP, html: pageHTML("<h1>Wypisano</h1>") },
    { id: "invalidLink", kind: "page", status: 404, csp: PAGE_CSP, html: pageHTML("<h1>Nieaktualny</h1>") },
  ],
};

// sitePreview stands in for the site: the preview at its path for the right
// key (`answer`: a body, or a Response as it is), a 401 for another key.
export function sitePreview(answer: unknown = PREVIEW) {
  const calls: { url: string; auth: string | null }[] = [];
  const fetchFn = (async (input: string | URL, init?: RequestInit) => {
    const url = String(input);
    const auth = new Headers(init?.headers).get("authorization");
    calls.push({ url, auth });
    if (auth !== `Bearer ${KEY}`) return Response.json({ error: "unauthorized" }, { status: 401 });
    return answer instanceof Response ? answer : Response.json(answer);
  }) as typeof fetch;
  return { calls, fetchFn };
}

// withSite runs fn with globalThis.fetch standing in for the site (the
// preview) and for Resend (each mail recorded; `mail` answers the n-th).
export async function withSite<T>(
  fn: (sent: Record<string, unknown>[], calls: { url: string; auth: string | null }[]) => Promise<T>,
  answer: unknown = PREVIEW,
  mail: (n: number) => Response = () => Response.json({ id: "msg" }),
): Promise<T> {
  const original = globalThis.fetch;
  const sent: Record<string, unknown>[] = [];
  const site = sitePreview(answer);
  globalThis.fetch = (async (input: string | URL, init?: RequestInit) => {
    if (!String(input).startsWith("https://api.resend.com/")) return site.fetchFn(input, init);
    sent.push(JSON.parse(String(init?.body)));
    return mail(sent.length);
  }) as typeof fetch;
  try {
    return await fn(sent, site.calls);
  } finally {
    globalThis.fetch = original;
  }
}
