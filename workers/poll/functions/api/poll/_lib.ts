// Shared helpers for the poll worker. A leading underscore keeps this file out
// of the Pages route table — it is imported, never served.

export interface Env {
  POLL_DB?: D1Database; // this worker's own D1 binding …
  NEWSLETTER_DB?: D1Database; // … or the newsletter template's, so one database serves both
  POLL_TURNSTILE_SECRET?: string; // this worker's own Turnstile secret
  TURNSTILE_SECRET?: string; // shared fallback, read only when the prefixed one is unset
  NEWSLETTER_TURNSTILE_SECRET?: string; // last fallback: a page that shows both forms can use one widget key
}

export const json = (data: unknown, status = 200): Response =>
  new Response(JSON.stringify(data), {
    status,
    headers: { "content-type": "application/json", "cache-control": "no-store" },
  });

// database picks the D1 binding the votes go to. A site that already runs the
// newsletter template has NEWSLETTER_DB bound; the poll's one table sits next
// to `subscribers` there, so a poll needs no new binding.
export function database(env: Env): D1Database | undefined {
  return env.POLL_DB ?? env.NEWSLETTER_DB;
}

// turnstileSecret picks the secret a vote's token is verified with. Every
// worker in one Pages project shares one environment (#325), so the prefixed
// name is this worker's own; the shared TURNSTILE_SECRET comes next, and the
// newsletter's last, for a page where one site key serves both forms.
export function turnstileSecret(env: Env): string | undefined {
  return env.POLL_TURNSTILE_SECRET || env.TURNSTILE_SECRET || env.NEWSLETTER_TURNSTILE_SECRET;
}

// verifyTurnstile asks Siteverify whether token is a fresh, solved challenge.
// A network or parse failure is a failed check, never a pass. The visitor's
// address is not passed on (Siteverify takes it as an optional hint): the
// poll handles no IP at all.
export async function verifyTurnstile(secret: string, token: string): Promise<boolean> {
  const body = new FormData();
  body.append("secret", secret);
  body.append("response", token);
  try {
    const res = await fetch("https://challenges.cloudflare.com/turnstile/v0/siteverify", { method: "POST", body });
    const out = (await res.json()) as { success?: unknown };
    return out.success === true;
  } catch {
    return false;
  }
}
