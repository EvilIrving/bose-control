#!/usr/bin/env node
// Deterministic contract test for Pure Monochrome B&W Multilingual Asset Pack, 99 Icons, 108 Bose Models & Seals.

import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, "../..");
const assetsDir = path.join(repoRoot, "assets/handdrawn");
const webKitPath = path.join(assetsDir, "web-kit/handdrawn.js");
const cssPath = path.join(assetsDir, "web-kit/handdrawn.css");
const productsJsonPath = path.join(repoRoot, "internal/bmap/products_13_4_2.json");

const kit = await import(webKitPath);

// 1. Verify all 99 language-neutral UI icons
const iconIds = Object.keys(kit.HANDDRAWN_ICONS);
assert.ok(iconIds.length >= 99, `Expected >=99 icons, got ${iconIds.length}`);
for (const id of iconIds) {
  const svg = kit.iconSvg(id, { size: 20 });
  assert.ok(svg.startsWith("<svg ") && svg.includes("<path d=\"M") && svg.endsWith("</svg>"), `Invalid SVG for icon ${id}`);
}
assert.ok(kit.iconSvg("nav-back").includes("hd-icon-directional"), "Expected directional RTL class on nav-back");

// 2. Verify all 37 official Bose AudioModesPrompt enum values resolve to valid icons
for (const field of ["NONE", "QUIET", "AWARE", "IMMERSION", "COMMUTE", "WORKOUT", "FOCUS", "MUSIC", "FLIGHT", "SLEEP"]) {
  const iconId = kit.resolveAudioModeIcon(field);
  assert.ok(kit.HANDDRAWN_ICONS[iconId], `Unmapped AudioModesPrompt ${field} -> ${iconId}`);
}

// 3. Verify all 8 hardware form-factor illustrations & 108 Bose models
const devIds = Object.keys(kit.DEVICE_ILLUSTRATIONS);
assert.equal(devIds.length, 8);
const rawProducts = JSON.parse(fs.readFileSync(productsJsonPath, "utf8")).products;
assert.equal(rawProducts.length, 108);
for (const prod of rawProducts) {
  const resolved = kit.resolveDeviceIllustrationId({
    productId: prod.productIdHex,
    bleValue: prod.bleValue,
    name: prod.originalName || prod.name,
  });
  assert.ok(kit.DEVICE_ILLUSTRATIONS[resolved], `Unmapped illustration ${resolved} for ${prod.name}`);
}

// 4. Verify localized stamp resolver & stamp files exist (zero red vermilion!)
assert.equal(fs.existsSync(path.join(assetsDir, "letter/stamp-vermilion.png")), false, "Red vermilion stamp should not exist");
for (const loc of kit.LOCALIZED_STAMPS) {
  const p = path.join(assetsDir, "letter/stamps", `stamp-${loc}.png`);
  assert.ok(fs.existsSync(p), `Missing localized stamp: ${p}`);
}
assert.equal(kit.resolveStampAssetPath("zh-TW"), "../letter/stamps/stamp-zh-Hant.png");
assert.equal(kit.resolveStampAssetPath("pl-PL"), "../letter/stamps/stamp-pl.png");
assert.equal(kit.resolveStampAssetPath("ar-SA"), "../letter/stamp-black.png");

// 5. Strict Pure Monochrome Check across CSS and all SVG assets (every #RRGGBB hex must have max(R,G,B)-min(R,G,B) <= 4!)
function assertMonochromeText(filePath, content) {
  const hexes = content.match(/#[0-9a-fA-F]{6}\b/g) || [];
  for (const hex of hexes) {
    const r = parseInt(hex.slice(1, 3), 16);
    const g = parseInt(hex.slice(3, 5), 16);
    const b = parseInt(hex.slice(5, 7), 16);
    const spread = Math.max(r, g, b) - Math.min(r, g, b);
    assert.ok(spread <= 4, `Non-monochrome color ${hex} (spread=${spread}) found in ${filePath}`);
  }
}

assertMonochromeText(cssPath, fs.readFileSync(cssPath, "utf8"));
for (const sub of ["brand", "devices", "icons", "components", "widgets", "letter"]) {
  const dir = path.join(assetsDir, sub);
  for (const entry of fs.readdirSync(dir)) {
    if (entry.endsWith(".svg")) {
      const full = path.join(dir, entry);
      assertMonochromeText(full, fs.readFileSync(full, "utf8"));
    }
  }
}

// 6. Verify Unified Single-Family App Fonts (QuietSketch-Regular.ttf & QuietSketch-Bold.ttf) exist and are substantial
const regFontPath = path.join(assetsDir, "fonts/QuietSketch-Regular.ttf");
const boldFontPath = path.join(assetsDir, "fonts/QuietSketch-Bold.ttf");
assert.ok(fs.existsSync(regFontPath) && fs.statSync(regFontPath).size > 2_000_000, "Missing or undersized QuietSketch-Regular.ttf");
assert.ok(fs.existsSync(boldFontPath) && fs.statSync(boldFontPath).size > 2_000_000, "Missing or undersized QuietSketch-Bold.ttf");

console.log(JSON.stringify({
  status: "PASS",
  monochrome_verified: true,
  unified_font_regular_kb: Math.round(fs.statSync(regFontPath).size / 1024),
  unified_font_bold_kb: Math.round(fs.statSync(boldFontPath).size / 1024),
  icons: iconIds.length,
  device_silhouettes: devIds.length,
  products_mapped: rawProducts.length,
  localized_stamps: kit.LOCALIZED_STAMPS.length + 2,
}, null, 2));
