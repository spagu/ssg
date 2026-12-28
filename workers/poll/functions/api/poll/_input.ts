// Request parsing for the poll endpoint. A leading underscore keeps this file
// out of the Pages route table — it is imported, never served. Every function
// here is pure apart from reading the request body.

// MAX_BODY bounds a vote: an id, a number, a Turnstile token (at most 2048
// characters) and a short source fit in well under 4 KiB.
export const MAX_BODY = 4096;

// POLL_ID is the id rule the site build applies too (internal/generator,
// poll_registry.go): letters, digits, "-" and "_", at most 64 characters.
const POLL_ID = /^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$/;
const SOURCE = /^[A-Za-z0-9._~-]{1,64}$/;

export const isPollId = (raw: unknown): raw is string => typeof raw === "string" && POLL_ID.test(raw);

// readJSON returns the body as an object, or null when it is not JSON, not an
// object, or longer than max bytes. Only JSON is accepted: a cross-site page
// cannot send it without a preflight this endpoint never answers, and the
// script is the only client.
export async function readJSON(request: Request, max = MAX_BODY): Promise<Record<string, unknown> | null> {
  if (!(request.headers.get("content-type") || "").toLowerCase().includes("application/json")) return null;
  if (Number(request.headers.get("content-length") || "0") > max) return null;
  const text = await readCapped(request, max);
  if (text === null) return null;
  try {
    const data: unknown = JSON.parse(text);
    return data && typeof data === "object" && !Array.isArray(data) ? (data as Record<string, unknown>) : null;
  } catch {
    return null;
  }
}

// readCapped reads at most max bytes of the body and gives up beyond that, so
// a body without a Content-Length cannot make the function buffer megabytes.
async function readCapped(request: Request, max: number): Promise<string | null> {
  if (!request.body) return "";
  const reader = request.body.getReader();
  const chunks: Uint8Array[] = [];
  let size = 0;
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    size += value.byteLength;
    if (size > max) {
      await reader.cancel();
      return null;
    }
    chunks.push(value);
  }
  const all = new Uint8Array(size);
  let at = 0;
  for (const c of chunks) {
    all.set(c, at);
    at += c.byteLength;
  }
  return new TextDecoder().decode(all);
}

export interface Vote {
  id: string;
  choice: unknown; // checked against the poll's number of answers by the caller
  token: string;
  source: string | null;
}

// readVote picks the fields of a vote out of a parsed body, or null when the
// poll id is missing. The token is capped as Turnstile's are; a source that is
// not a plain utm_source value is dropped rather than refused, because it is
// only a label.
export function readVote(fields: Record<string, unknown>): Vote | null {
  if (typeof fields.id !== "string" || !fields.id) return null;
  const token = typeof fields.token === "string" ? fields.token.trim().slice(0, 2048) : "";
  const source = typeof fields.source === "string" && SOURCE.test(fields.source) ? fields.source : null;
  return { id: fields.id, choice: fields.choice, token, source };
}

// isChoice tells whether raw is the position of one of answers answers.
export const isChoice = (raw: unknown, answers: number): raw is number =>
  typeof raw === "number" && Number.isInteger(raw) && raw >= 0 && raw < answers;
