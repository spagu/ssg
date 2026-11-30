// Fixtures for the site's own mail and page texts (#472): a stand-in for the
// Pages ASSETS binding and a complete templates file.

// assets answers like the ASSETS binding: a string is served as a 200 file,
// a Response as it is, a missing path is a 404. It records each URL fetched.
export function assets(files: Record<string, string | Response | (() => never)>) {
  const fetched: string[] = [];
  return {
    fetched,
    async fetch(input: Request): Promise<Response> {
      fetched.push(input.url);
      const f = files[new URL(input.url).pathname];
      if (typeof f === "function") return f();
      if (f === undefined) return new Response("not found", { status: 404 });
      return typeof f === "string" ? new Response(f, { headers: { "content-type": "application/json" } }) : f;
    },
  };
}

export const PATH = "/newsletter-mails.json";

export const TEMPLATES = {
  pl: {
    confirm: {
      subject: "Potwierdź zapis na Example",
      preheader: "Jedno kliknięcie i gotowe",
      text: "Cześć! Kliknij: {{confirm_url}}",
      html: '<p>Cześć!</p><p><a href="{{confirm_url}}">Potwierdzam</a></p>',
    },
    confirmed: { title: "Jesteś z nami", html: "<p>Pierwszy list przyjdzie w piątek.</p><p><b>Do zobaczenia!</b></p>" },
    welcome: {
      subject: "Witaj w Example",
      preheader: "Na dobry początek",
      text: "Dzień dobry! Wypisz się: {{unsubscribe_url}}",
      html: "<p>Dzień dobry!</p>",
    },
  },
};

export const FILE = JSON.stringify(TEMPLATES);
