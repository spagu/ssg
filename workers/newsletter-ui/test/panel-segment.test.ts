// #468: the segment's status in the panel — the words on a campaign's page,
// and the editor's choice round-tripping through the form model.
import { test } from "node:test";
import assert from "node:assert/strict";
import { createI18n } from "../public/js/core/i18n.js";
import { createFormat } from "../public/js/core/format.js";
import en from "../public/js/strings/en.js";
import pl from "../public/js/strings/pl.js";
import { SEGMENT_STATUSES, fieldsOf, payloadFrom, segmentText } from "../public/js/models/campaign.js";

const fmt = createFormat("en-GB", "UTC");
const app = (lang = "en") => ({ t: createI18n(lang, { en, pl }, {}, fmt.number).t, fmt, lang });

test("segmentText: status first, then languages and tags; no status reads as confirmed", () => {
  assert.equal(segmentText(app(), { languages: [], tags: [], tagMode: "any" }), "Confirmed subscribers");
  assert.equal(segmentText(app(), { status: "pending", languages: ["pl"], tags: ["news"], tagMode: "all" }), "Pending subscribers · in Polish · tagged news (all)");
  assert.equal(segmentText(app("pl"), { status: "pending", languages: [], tags: [], tagMode: "any" }), "Oczekujący subskrybenci");
});

test("editor form: the status survives fieldsOf → payloadFrom; only the two statuses exist", () => {
  assert.deepEqual(SEGMENT_STATUSES, ["confirmed", "pending"]);
  const f = fieldsOf({ subject: "S", body: "B", segment: { status: "pending", languages: [], tags: [], tagMode: "any" } });
  assert.equal(payloadFrom(f).body.segment.status, "pending");
});
