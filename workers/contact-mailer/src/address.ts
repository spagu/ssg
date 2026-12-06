// Mail address checks for the contact mailer (#501).
//
// Only the plain dot-atom form is accepted (local@example.com): no display
// name, no quoted local part, no comments and no IDN. Anything that passes can
// be written into a header as it is, so nothing that fails here ever reaches
// one.

const atext = "[A-Za-z0-9!#$%&'*+/=?^_`{|}~-]+";
const label = "[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?";
const addressPattern = new RegExp(`^${atext}(?:\\.${atext})*@${label}(?:\\.${label})+$`);

// isAddress reports whether value is a plain mail address within the RFC 5321
// limits (64 characters before the @, 254 in all).
export function isAddress(value: unknown): value is string {
  if (typeof value !== "string" || value.length > 254) return false;
  const at = value.lastIndexOf("@");
  return at > 0 && at <= 64 && addressPattern.test(value);
}

// domainOf returns the domain part of an address isAddress accepted.
export function domainOf(address: string): string {
  return address.slice(address.lastIndexOf("@") + 1);
}
