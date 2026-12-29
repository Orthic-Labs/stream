import assert from "node:assert/strict";
import { test } from "node:test";
import {
  formatDelay,
  languageLabel,
  normalizeLang,
  pickPreferredSubtitle,
  posForPosition,
  scaleForSize,
} from "../../src/lib/subtitles.ts";

test("normalizeLang maps ISO-639-2/BCP-47 codes to canonical base tags", () => {
  assert.equal(normalizeLang("eng"), "en");
  assert.equal(normalizeLang("en-US"), "en");
  assert.equal(normalizeLang("fre"), "fr");
  assert.equal(normalizeLang("hin"), "hi");
  assert.equal(normalizeLang("und"), "");
  assert.equal(normalizeLang(null), "");
  assert.equal(languageLabel("eng"), "English");
});

test("pickPreferredSubtitle prefers embedded tracks, falls back to external, and honors off", () => {
  const embedded = [
    { id: 1, lang: "spa", title: "Spanish", selected: false },
    { id: 2, lang: "eng", title: "English", selected: false },
  ];
  const external = [
    { id: "os-1", lang: "eng", url: "https://subs.example.com/en.vtt", addonName: "OpenSubtitles" },
    { id: "os-2", lang: "fra", url: "https://subs.example.com/fr.vtt", addonName: "OpenSubtitles" },
  ];

  assert.deepEqual(pickPreferredSubtitle("off", embedded, external), { kind: "off" });
  assert.deepEqual(pickPreferredSubtitle("en", embedded, external), {
    kind: "embedded",
    track: embedded[1],
  });
  assert.deepEqual(pickPreferredSubtitle("fr", embedded, external), {
    kind: "external",
    subtitle: external[1],
  });
  assert.equal(pickPreferredSubtitle("ja", embedded, external), null);
});

test("subtitle scale, position, and delay formatters produce expected values", () => {
  assert.equal(scaleForSize("small"), 0.85);
  assert.equal(scaleForSize("medium"), 1.15);
  assert.equal(scaleForSize("xlarge"), 1.85);
  assert.equal(posForPosition("low"), 97);
  assert.equal(posForPosition("standard"), 91);
  assert.equal(posForPosition("raised"), 82);
  assert.equal(formatDelay(0), "0.0 s");
  assert.equal(formatDelay(-0), "0.0 s");
  assert.equal(formatDelay(0.5), "+0.5 s");
  assert.equal(formatDelay(-1.5), "-1.5 s");
});
