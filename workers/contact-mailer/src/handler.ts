// The contact mailer's request handling (#501), kept apart from the
// `cloudflare:email` import in index.ts so it runs under Node in tests.
//
// It takes POST {subject, text, replyTo:{email,name}} as JSON — what the
// contact-form worker sends through its MAILER service binding — and hands one
// raw message from MAIL_FROM to MAIL_TO to the EMAIL send_email binding.
// Errors are JSON ({"error": "…"}); the reason for a configuration or send
// failure goes to the log only, never into the response.

import { isAddress } from "./address";
import { buildMessage } from "./mime";

export interface MailerEnv {
  MAIL_FROM?: string;
  MAIL_TO?: string;
  EMAIL?: { send(message: unknown): Promise<unknown> };
}

export interface Deps {
  // Wraps the raw message for the binding: `new EmailMessage(…)` in a Worker.
  newMessage: (from: string, to: string, raw: string) => unknown;
  now?: () => Date;
  newId?: () => string;
}

interface Input {
  subject: string;
  text: string;
  replyTo?: { email: string; name?: string };
}

export const MAX_BODY_BYTES = 64 * 1024;
export const MAX_SUBJECT = 300;
export const MAX_TEXT = 32 * 1024;
export const MAX_NAME = 200;

const json = (data: unknown, status = 200, extra: Record<string, string> = {}): Response =>
  new Response(JSON.stringify(data), { status, headers: { "content-type": "application/json", ...extra } });

const isText = (v: unknown, max: number): v is string => typeof v === "string" && v.length > 0 && v.length <= max;

// configError names what is missing from the environment, or returns "".
function configError(env: MailerEnv): string {
  if (!isAddress(env.MAIL_FROM)) return "MAIL_FROM is not set to a plain address";
  if (!isAddress(env.MAIL_TO)) return "MAIL_TO is not set to a plain address";
  if (!env.EMAIL) return "the EMAIL send_email binding is missing";
  return "";
}

// parseInput checks the decoded body. It returns the input or the reason it
// is refused. An invalid replyTo address is not a refusal: the message is sent
// without Reply-To (buildMessage leaves it out).
function parseInput(data: unknown): Input | string {
  if (typeof data !== "object" || data === null || Array.isArray(data)) return "the body must be a JSON object";
  const { subject, text, replyTo } = data as Record<string, unknown>;
  if (!isText(subject, MAX_SUBJECT)) return `subject must be a string of 1 to ${MAX_SUBJECT} characters`;
  if (!isText(text, MAX_TEXT)) return `text must be a string of 1 to ${MAX_TEXT} characters`;
  if (replyTo === undefined) return { subject, text };
  const r = replyTo as Record<string, unknown> | null;
  const nameOk = r?.name === undefined || (typeof r.name === "string" && r.name.length <= MAX_NAME);
  if (typeof r !== "object" || r === null || typeof r.email !== "string" || !nameOk) {
    return `replyTo must be {email, name} with a name of at most ${MAX_NAME} characters`;
  }
  return { subject, text, replyTo: { email: r.email, name: r.name as string | undefined } };
}

// readBody returns the request body as text, or null when it is over the limit.
async function readBody(request: Request): Promise<string | null> {
  if (Number(request.headers.get("content-length") ?? 0) > MAX_BODY_BYTES) return null;
  const bytes = await request.arrayBuffer();
  return bytes.byteLength > MAX_BODY_BYTES ? null : new TextDecoder().decode(bytes);
}

export async function handle(request: Request, env: MailerEnv, deps: Deps): Promise<Response> {
  if (request.method !== "POST") return json({ error: "method not allowed" }, 405, { allow: "POST" });

  const misconfigured = configError(env);
  if (misconfigured) {
    console.error(`contact-mailer: not configured: ${misconfigured}`);
    return json({ error: "mailer not configured" }, 500);
  }

  const body = await readBody(request);
  if (body === null) return json({ error: "request body too large" }, 413);
  let data: unknown;
  try {
    data = JSON.parse(body);
  } catch {
    return json({ error: "invalid JSON" }, 400);
  }
  const input = parseInput(data);
  if (typeof input === "string") return json({ error: input }, 400);

  const from = env.MAIL_FROM as string;
  const to = env.MAIL_TO as string;
  const raw = buildMessage({
    from,
    to,
    ...input,
    date: (deps.now ?? (() => new Date()))(),
    id: (deps.newId ?? (() => crypto.randomUUID()))(),
  });
  try {
    await env.EMAIL!.send(deps.newMessage(from, to, raw));
  } catch (e) {
    console.error(`contact-mailer: send failed: ${e}`);
    return json({ error: "send failed" }, 500);
  }
  return json({ ok: true });
}
