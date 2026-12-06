// Stand-in for the Workers runtime's `cloudflare:email` module in tests
// (#501): an EmailMessage that only keeps what it was given.
export class EmailMessage {
  constructor(from, to, raw) {
    this.from = from;
    this.to = to;
    this.raw = raw;
  }
}
