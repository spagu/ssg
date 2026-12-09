// Cloudflare Pages Function: anonymous banner statistics (optional).
// POST /api/consent/stats — counts how often the banner was shown and how
// visitors answered, with no visitor identifier. The banner sends one tiny
// event per occurrence when its `statsEndpoint` key is set:
//
//   { "event": "shown" | "accept_all" | "reject_all" | "custom" | "reopened",
//     "version": "<policy version>" }
//
// Stored: one Workers Analytics Engine data point per event. Analytics Engine
// takes concurrent writes without read-modify-write, which a KV counter would
// lose. The data point is blob1 = event, blob2 = version, blob3 = country
// (edge-resolved, may be empty), double1 = 1. No IP, no user agent, no id, no
// cookie value, no categories.
//
// Like log.ts, the endpoint is same-origin by construction (no CORS headers,
// so a JSON POST from another origin fails its preflight) and has no
// Turnstile; the input is bounded instead (512 bytes, closed event list).
//
// Bindings (optional — without it the endpoint answers 204 and stores nothing):
//   CONSENT_STATS   Analytics Engine dataset binding

interface Env {
  CONSENT_STATS?: AnalyticsEngineDataset;
}

const EVENTS: ReadonlySet<string> = new Set(["shown", "accept_all", "reject_all", "custom", "reopened"]);
const MAX_BODY = 512;
const VERSION = /^[A-Za-z0-9._-]{1,32}$/;

const reply = (status: number, error?: string): Response =>
  new Response(error ? JSON.stringify({ error }) : null, {
    status,
    headers: { "cache-control": "no-store", ...(error ? { "content-type": "application/json" } : {}) },
  });

export const onRequestPost: PagesFunction<Env> = async ({ request, env }) => {
  const text = await request.text();
  // Measure bytes, not characters: multi-byte input must not slip past the cap.
  if (new TextEncoder().encode(text).length > MAX_BODY) return reply(413, "body too large");

  let payload: unknown;
  try {
    payload = JSON.parse(text);
  } catch {
    return reply(400, "invalid JSON");
  }
  if (payload === null || typeof payload !== "object" || Array.isArray(payload)) {
    return reply(400, "expected a JSON object");
  }
  const { event, version } = payload as { event?: unknown; version?: unknown };
  if (typeof event !== "string" || !EVENTS.has(event)) return reply(400, "unknown event");

  // A bad version is dropped, never a reason to reject the count.
  const ver = typeof version === "string" && VERSION.test(version) ? version : "";

  env.CONSENT_STATS?.writeDataPoint({
    blobs: [event, ver, (request.cf?.country as string) || ""],
    doubles: [1],
    indexes: [event],
  });
  return reply(204);
};
