// contact-mailer: a standalone Worker that sends the contact form's messages
// through Cloudflare Email Routing (#501). Pages Functions cannot declare a
// send_email binding, so the contact-form worker reaches this one through a
// service binding (MAILER) and this one holds the EMAIL binding.
//
// workers_dev = false in wrangler.toml: there is no public URL, the service
// binding is the only way in. See README.md for the setup.

import { EmailMessage } from "cloudflare:email";
import { handle, type MailerEnv } from "./handler";

export default {
  fetch(request: Request, env: MailerEnv): Promise<Response> {
    return handle(request, env, { newMessage: (from, to, raw) => new EmailMessage(from, to, raw) });
  },
};
