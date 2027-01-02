#!/usr/bin/env python3
"""Compile generated pure monochrome hand-drawn assets into Web (ESM + CSS) and SwiftUI kits."""

from __future__ import annotations

import json
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
if str(HERE) not in sys.path:
    sys.path.insert(0, str(HERE))

from build_icons import ACTION_BUTTON_ICON_MAP, AUDIO_MODE_ICON_MAP
from build_illustrations import build_logo_headphone_mark_path

REPO_ROOT = HERE.parents[1]
ASSETS_DIR = REPO_ROOT / "assets" / "handdrawn"
WEB_KIT_DIR = ASSETS_DIR / "web-kit"
SWIFT_KIT_DIR = ASSETS_DIR / "swift-kit"


def export_web_kit() -> dict[str, str]:
    WEB_KIT_DIR.mkdir(parents=True, exist_ok=True)
    icons_manifest = json.loads((ASSETS_DIR / "icons" / "icons-manifest.json").read_text("utf-8"))
    devices_manifest = json.loads((ASSETS_DIR / "devices" / "devices-manifest.json").read_text("utf-8"))
    prod_map = json.loads((ASSETS_DIR / "devices" / "product-illustration-map.json").read_text("utf-8"))

    by_pid: dict[str, str] = {}
    by_ble: dict[str, str] = {}
    for entry in prod_map.values():
        pid_hex = str(entry.get("productIdHex") or "").upper()
        pid_num = entry.get("productId")
        ble_val = entry.get("bleValue")
        illust = str(entry["illustration"])
        if pid_hex and pid_hex != "0X0000":
            by_pid[pid_hex] = illust
        if isinstance(pid_num, int) and pid_num > 0:
            by_pid[str(pid_num)] = illust
        if isinstance(ble_val, int) and ble_val >= 0:
            by_ble[str(ble_val)] = illust

    logo_hp_24 = build_logo_headphone_mark_path(24.0, hw=18.0)

    # Pure Black & White Monochrome CSS (Single Unified "Quiet Sketch" Font Family + automatic RTL directional icon mirroring!)
    css_text = """/* Pure Monochrome Black & White Hand-Drawn Design System & Unified Single-Family Multilingual Fonts */
@font-face {
  font-family: "Quiet Sketch";
  src: url("../fonts/QuietSketch-Regular.woff2") format("woff2"),
       url("../fonts/QuietSketch-Regular.ttf") format("truetype");
  font-weight: 400;
  font-style: normal;
  font-display: swap;
}

@font-face {
  font-family: "Quiet Sketch";
  src: url("../fonts/QuietSketch-Bold.woff2") format("woff2"),
       url("../fonts/QuietSketch-Bold.ttf") format("truetype");
  font-weight: 700;
  font-style: normal;
  font-display: swap;
}

@font-face {
  font-family: "Quiet Sketch Ink";
  src: url("../fonts/QuietSketchInk-Regular.woff2") format("woff2"),
       url("../fonts/QuietSketchInk-Regular.ttf") format("truetype");
  font-weight: 400;
  font-style: normal;
  font-display: swap;
}

@font-face {
  font-family: "Quiet Sketch Pencil";
  src: url("../fonts/QuietSketchPencil-Regular.woff2") format("woff2"),
       url("../fonts/QuietSketchPencil-Regular.ttf") format("truetype");
  font-weight: 400;
  font-style: normal;
  font-display: swap;
}

@font-face {
  font-family: "Quiet Sketch CJK Ink";
  src: url("../fonts/QuietSketchCJKInk-Subset.woff2") format("woff2"),
       url("../fonts/QuietSketchCJKInk-Subset.ttf") format("truetype");
  font-weight: 400;
  font-style: normal;
  font-display: swap;
}

@font-face {
  font-family: "Quiet Sketch CJK Pencil";
  src: url("../fonts/QuietSketchCJKPencil-Subset.woff2") format("woff2"),
       url("../fonts/QuietSketchCJKPencil-Subset.ttf") format("truetype");
  font-weight: 400;
  font-style: normal;
  font-display: swap;
}

:root {
  --hd-bg: #FFFFFF;
  --hd-surface: #F6F6F6;
  --hd-ink: #111111;
  --hd-muted: #767676;
  --hd-hairline: #E5E5E5;
  --hd-tone-wash: #EFEFEF;
  --hd-tone-wash-strong: #E5E5E5;
  --hd-font-sans: "Quiet Sketch", sans-serif;
  --hd-font-display: "Quiet Sketch", sans-serif;
  --hd-font-body: "Quiet Sketch", sans-serif;
  --hd-font-mono: "Quiet Sketch", sans-serif;
  --hd-font-pencil: "Quiet Sketch CJK Pencil", sans-serif;
}

@media (prefers-color-scheme: dark) {
  :root {
    --hd-bg: #0D0D0D;
    --hd-surface: #161616;
    --hd-ink: #F5F5F5;
    --hd-muted: #969696;
    --hd-hairline: #282828;
    --hd-tone-wash: #1E1E1E;
    --hd-tone-wash-strong: #2A2A2A;
  }
}

.hd-display {
  font-family: var(--hd-font-display);
  letter-spacing: 0.01em;
}

.hd-pencil {
  font-family: var(--hd-font-pencil);
}

.hd-icon {
  display: inline-block;
  vertical-align: middle;
  fill: currentColor;
  flex-shrink: 0;
}

/* Automatic RTL mirroring for directional navigation icons (Arabic / Hebrew) */
[dir="rtl"] .hd-icon-directional {
  transform: scaleX(-1);
}

/* Elastic multilingual pill & tile layout (handles 2-char CJK through 24-char German compounds) */
.hd-elastic-pill {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 8px 16px;
  min-height: 36px;
  max-width: 100%;
  color: var(--hd-ink);
  background: transparent;
  line-height: 1.25;
  overflow-wrap: anywhere;
}

.hd-elastic-pill[data-active="true"] {
  color: var(--hd-bg);
  background: var(--hd-ink);
  border-radius: 999px;
}
"""
    css_path = WEB_KIT_DIR / "handdrawn.css"
    css_path.write_text(css_text, "utf-8")

    js_text = f"""// Auto-generated by tools/handcraft/build_exports.py — DO NOT EDIT BY HAND.
// Pure Monochrome Black & White Multilingual Hand-Drawn Asset & Elastic UI Component Kit.

export const BRAND_HEADPHONE_MARK_24 = {json.dumps(logo_hp_24)};

export const HANDDRAWN_ICONS = {json.dumps(icons_manifest, ensure_ascii=False, indent=2)};

export const AUDIO_MODE_ICON_MAP = {json.dumps(AUDIO_MODE_ICON_MAP, ensure_ascii=False, indent=2)};

export const ACTION_BUTTON_ICON_MAP = {json.dumps(ACTION_BUTTON_ICON_MAP, ensure_ascii=False, indent=2)};

export const DEVICE_ILLUSTRATIONS = {json.dumps(devices_manifest, ensure_ascii=False, indent=2)};

export const PRODUCT_ILLUSTRATION_BY_ID = {json.dumps(by_pid, ensure_ascii=False, indent=2)};

export const PRODUCT_ILLUSTRATION_BY_BLE = {json.dumps(by_ble, ensure_ascii=False, indent=2)};

export const LOCALIZED_STAMPS = ["en", "zh-Hans", "zh-Hant", "ja", "ko", "de", "fr", "es", "pl", "ru"];

const DIRECTIONAL_ICONS = new Set(["nav-back", "nav-chevron-right"]);

export function resolveDeviceIllustrationId({{ productId = null, bleValue = null, name = "" }} = {{}}) {{
  if (productId !== null && productId !== undefined) {{
    const key = typeof productId === "number" ? String(productId) : String(productId).toUpperCase();
    if (PRODUCT_ILLUSTRATION_BY_ID[key]) return PRODUCT_ILLUSTRATION_BY_ID[key];
  }}
  if (bleValue !== null && bleValue !== undefined && PRODUCT_ILLUSTRATION_BY_BLE[String(bleValue)]) {{
    return PRODUCT_ILLUSTRATION_BY_BLE[String(bleValue)];
  }}
  const low = String(name || "").toLowerCase();
  if (low.includes("700") && !low.includes("soundbar")) return "over-ear-700";
  if (low.includes("frames")) return "audio-frames";
  if (low.includes("open")) return "earbuds-open-clip";
  if (low.includes("quietcontrol") || low.includes("30") || low.includes("hearphones") || low.includes("soundwear")) return "neckband";
  if (low.includes("earbuds") || low.includes("soundsport")) return "earbuds-in-ear";
  if (low.includes("soundlink") || low.includes("revolve") || low.includes("speaker") || low.includes("soundbar")) return "portable-speaker";
  if (low.includes("ultra")) return "over-ear-ultra";
  return "over-ear-classic";
}}

export function resolveAudioModeIcon(promptEnumName) {{
  const key = String(promptEnumName || "").toUpperCase();
  return AUDIO_MODE_ICON_MAP[key] || "mode-quiet";
}}

export function resolveActionButtonIcon(actionEnumName) {{
  return ACTION_BUTTON_ICON_MAP[String(actionEnumName || "")] || "ctrl-shortcut";
}}

export function resolveStampAssetPath(locale = "", {{ dark = false, baseDir = "../letter" }} = {{}}) {{
  if (dark) return `${{baseDir}}/stamp-white.png`;
  const norm = String(locale || "").trim();
  if (LOCALIZED_STAMPS.includes(norm)) return `${{baseDir}}/stamps/stamp-${{norm}}.png`;
  const prefix = norm.split("-")[0].toLowerCase();
  if (prefix === "zh") {{
    const isHant = /hant|tw|hk|mo/i.test(norm);
    return `${{baseDir}}/stamps/stamp-${{isHant ? "zh-Hant" : "zh-Hans"}}.png`;
  }}
  const match = LOCALIZED_STAMPS.find((s) => s.toLowerCase() === prefix);
  return match ? `${{baseDir}}/stamps/stamp-${{match}}.png` : `${{baseDir}}/stamp-black.png`;
}}

export function iconSvg(id, {{ size = 24, className = "hd-icon" }} = {{}}) {{
  const entry = HANDDRAWN_ICONS[id];
  if (!entry) return "";
  const dirCls = DIRECTIONAL_ICONS.has(id) ? " hd-icon-directional" : "";
  return `<svg class="${{className}}${{dirCls}}" viewBox="${{entry.viewBox}}" width="${{size}}" height="${{size}}" aria-hidden="true"><path d="${{entry.d}}" fill="currentColor"/></svg>`;
}}

export function deviceIllustrationSvg(idOrQuery, {{ width = 240, showWash = true, showDraft = true }} = {{}}) {{
  const id = typeof idOrQuery === "string" && DEVICE_ILLUSTRATIONS[idOrQuery]
    ? idOrQuery
    : resolveDeviceIllustrationId(typeof idOrQuery === "object" ? idOrQuery : {{ name: idOrQuery }});
  const spec = DEVICE_ILLUSTRATIONS[id] || DEVICE_ILLUSTRATIONS["over-ear-classic"];
  const h = Math.round((width * 240) / 320);
  const parts = [];
  if (showWash && Array.isArray(spec.washes)) {{
    for (const w of spec.washes) {{
      parts.push(`<path d="${{w.d}}" fill="var(--hd-tone-wash)" class="hd-device-wash"/>`);
    }}
  }}
  if (showDraft && spec.draft) {{
    parts.push(`<path d="${{spec.draft}}" fill="currentColor" fill-opacity="0.28"/>`);
  }}
  parts.push(`<path d="${{spec.ink}}" fill="currentColor"/>`);
  return `<svg class="hd-device-illust" viewBox="${{spec.viewBox}}" width="${{width}}" height="${{h}}" aria-hidden="true">${{parts.join("")}}</svg>`;
}}

// Elastic width/height hand-drawn border path (maintains constant stroke weight at any localized label width!)
export function wobblyRectPath(w, h, {{ radius = 14, seed = 17, amp = 1.05 }} = {{}}) {{
  let s = (seed >>> 0) || 1;
  const rnd = () => {{
    s = (s * 1664525 + 1013904223) >>> 0;
    return (s / 4294967295 - 0.5) * 2 * amp;
  }};
  const r = Math.min(radius, w * 0.48, h * 0.48);
  const x0 = 1.5, y0 = 1.5, x1 = Math.max(x0 + 4, w - 1.5), y1 = Math.max(y0 + 4, h - 1.5);
  const mxT = (x0 + x1) * 0.5, myR = (y0 + y1) * 0.5;
  return [
    `M${{(x0 + r).toFixed(1)}},${{(y0 + rnd()).toFixed(1)}}`,
    `Q${{mxT.toFixed(1)}},${{(y0 + rnd()).toFixed(1)}} ${{(x1 - r).toFixed(1)}},${{(y0 + rnd()).toFixed(1)}}`,
    `Q${{(x1 + rnd() * 0.6).toFixed(1)}},${{(y0 + rnd() * 0.6).toFixed(1)}} ${{(x1 + rnd()).toFixed(1)}},${{(y0 + r).toFixed(1)}}`,
    `Q${{(x1 + rnd()).toFixed(1)}},${{myR.toFixed(1)}} ${{(x1 + rnd()).toFixed(1)}},${{(y1 - r).toFixed(1)}}`,
    `Q${{(x1 + rnd() * 0.6).toFixed(1)}},${{(y1 + rnd() * 0.6).toFixed(1)}} ${{(x1 - r).toFixed(1)}},${{(y1 + rnd()).toFixed(1)}}`,
    `Q${{mxT.toFixed(1)}},${{(y1 + rnd()).toFixed(1)}} ${{(x0 + r).toFixed(1)}},${{(y1 + rnd()).toFixed(1)}}`,
    `Q${{(x0 + rnd() * 0.6).toFixed(1)}},${{(y1 + rnd() * 0.6).toFixed(1)}} ${{(x0 + rnd()).toFixed(1)}},${{(y1 - r).toFixed(1)}}`,
    `Q${{(x0 + rnd()).toFixed(1)}},${{myR.toFixed(1)}} ${{(x0 + rnd()).toFixed(1)}},${{(y0 + r).toFixed(1)}}`,
    `Q${{(x0 + rnd() * 0.6).toFixed(1)}},${{(y0 + rnd() * 0.6).toFixed(1)}} ${{(x0 + r + 2.5).toFixed(1)}},${{(y0 + rnd() * 0.5).toFixed(1)}}`,
  ].join(" ");
}}

export function elasticFrameSvg(w, h, {{ radius = 14, seed = 17, strokeWidth = 1.75, filled = false }} = {{}}) {{
  const d = wobblyRectPath(w, h, {{ radius, seed }});
  const fill = filled ? "currentColor" : "none";
  return `<svg class="hd-elastic-frame" viewBox="0 0 ${{w}} ${{h}}" width="${{w}}" height="${{h}}" aria-hidden="true"><path d="${{d}}" fill="${{fill}}" stroke="currentColor" stroke-width="${{strokeWidth}}" stroke-linecap="round" stroke-linejoin="round" vector-effect="non-scaling-stroke"/></svg>`;
}}
"""
    js_path = WEB_KIT_DIR / "handdrawn.js"
    js_path.write_text(js_text, "utf-8")
    return {"css": str(css_path), "js": str(js_path)}


def _camel_case(slug: str) -> str:
    parts = slug.split("-")
    return parts[0] + "".join(p.title() for p in parts[1:])


def export_swift_kit() -> str:
    SWIFT_KIT_DIR.mkdir(parents=True, exist_ok=True)
    icons_manifest = json.loads((ASSETS_DIR / "icons" / "icons-manifest.json").read_text("utf-8"))
    logo_hp_24 = build_logo_headphone_mark_path(24.0, hw=18.0)

    enum_cases = []
    switch_arms = []
    for icon_id, spec in icons_manifest.items():
        case_name = _camel_case(icon_id)
        enum_cases.append(f'    case {case_name} = "{icon_id}"')
        switch_arms.append(f'        case .{case_name}: return "{spec["d"]}"')

    mode_arms = []
    for mode_k, ic_id in AUDIO_MODE_ICON_MAP.items():
        mode_arms.append(f'        case "{mode_k}": return .{_camel_case(ic_id)}')

    swift_code = f"""// Auto-generated by tools/handcraft/build_exports.py — DO NOT EDIT BY HAND.
// Pure Monochrome Vector Hand-Drawn Icons & Elastic Multilingual Shapes for iOS Widgets, ControlWidget, and macOS.

import SwiftUI

public enum QuietSketchFont {{
    public static let familyName = "Quiet Sketch"
    public static let regularFile = "QuietSketch-Regular.ttf"
    public static let boldFile = "QuietSketch-Bold.ttf"

    public static func custom(size: CGFloat, weight: Font.Weight = .regular) -> Font {{
        Font.custom(familyName, size: size).weight(weight)
    }}
}}

public enum HanddrawnIcon: String, CaseIterable, Sendable {{
    case brandHeadphoneMark = "brand-headphone-mark"
{chr(10).join(enum_cases)}

    public static func forAudioMode(_ promptName: String) -> HanddrawnIcon {{
        switch promptName.uppercased() {{
{chr(10).join(mode_arms)}
        default: return .modeQuiet
        }}
    }}

    public var isDirectional: Bool {{
        self == .navBack || self == .navChevronRight
    }}

    public var svgPathData: String {{
        switch self {{
        case .brandHeadphoneMark: return "{logo_hp_24}"
{chr(10).join(switch_arms)}
        }}
    }}
}}

public struct HanddrawnIconShape: Shape {{
    public let icon: HanddrawnIcon

    public init(_ icon: HanddrawnIcon) {{
        self.icon = icon
    }}

    public func path(in rect: CGRect) -> Path {{
        let base = SVGPolylinePathParser.parse(icon.svgPathData)
        let scale = min(rect.width, rect.height) / 24.0
        let dx = rect.minX + (rect.width - 24.0 * scale) * 0.5
        let dy = rect.minY + (rect.height - 24.0 * scale) * 0.5
        return base.applying(CGAffineTransform(scaleX: scale, y: scale).concatenating(CGAffineTransform(translationX: dx, y: dy)))
    }}
}}

/// Elastic hand-drawn rounded frame / capsule that adapts cleanly to any localized label width without distorting stroke thickness.
public struct HanddrawnElasticFrame: Shape {{
    public let cornerRadius: CGFloat
    public let seed: UInt32
    public let amplitude: CGFloat

    public init(cornerRadius: CGFloat = 14, seed: UInt32 = 17, amplitude: CGFloat = 1.0) {{
        self.cornerRadius = cornerRadius
        self.seed = seed
        self.amplitude = amplitude
    }}

    public func path(in rect: CGRect) -> Path {{
        var state = seed == 0 ? 1 : seed
        func jitter() -> CGFloat {{
            state = state &* 1664525 &+ 1013904223
            let u = CGFloat(state) / CGFloat(UInt32.max)
            return (u - 0.5) * 2.0 * amplitude
        }}

        let r = min(cornerRadius, rect.width * 0.48, rect.height * 0.48)
        let x0 = rect.minX + 1.0, y0 = rect.minY + 1.0
        let x1 = max(x0 + 4.0, rect.maxX - 1.0), y1 = max(y0 + 4.0, rect.maxY - 1.0)
        let mx = (x0 + x1) * 0.5, my = (y0 + y1) * 0.5

        var p = Path()
        p.move(to: CGPoint(x: x0 + r, y: y0 + jitter()))
        p.addQuadCurve(to: CGPoint(x: x1 - r, y: y0 + jitter()), control: CGPoint(x: mx, y: y0 + jitter()))
        p.addQuadCurve(to: CGPoint(x: x1 + jitter(), y: y0 + r), control: CGPoint(x: x1, y: y0))
        p.addQuadCurve(to: CGPoint(x: x1 + jitter(), y: y1 - r), control: CGPoint(x: x1 + jitter(), y: my))
        p.addQuadCurve(to: CGPoint(x: x1 - r, y: y1 + jitter()), control: CGPoint(x: x1, y: y1))
        p.addQuadCurve(to: CGPoint(x: x0 + r, y: y1 + jitter()), control: CGPoint(x: mx, y: y1 + jitter()))
        p.addQuadCurve(to: CGPoint(x: x0 + jitter(), y: y1 - r), control: CGPoint(x: x0, y: y1))
        p.addQuadCurve(to: CGPoint(x: x0 + jitter(), y: y0 + r), control: CGPoint(x: x0 + jitter(), y: my))
        p.addQuadCurve(to: CGPoint(x: x0 + r + 2.0, y: y0 + jitter() * 0.5), control: CGPoint(x: x0, y: y0))
        return p
    }}
}}

private enum SVGPolylinePathParser {{
    static func parse(_ d: String) -> Path {{
        var path = Path()
        let chars = Array(d)
        var i = 0
        let n = chars.count

        func skipSep() {{
            while i < n && (chars[i] == " " || chars[i] == ",") {{ i += 1 }}
        }}

        func readDouble() -> CGFloat? {{
            skipSep()
            let start = i
            if i < n && (chars[i] == "-" || chars[i] == "+") {{ i += 1 }}
            while i < n && (chars[i].isNumber || chars[i] == ".") {{ i += 1 }}
            guard i > start, let val = Double(String(chars[start..<i])) else {{ return nil }}
            return CGFloat(val)
        }}

        while i < n {{
            skipSep()
            if i >= n {{ break }}
            let cmd = chars[i]
            i += 1
            switch cmd {{
            case "M":
                if let x = readDouble(), let y = readDouble() {{ path.move(to: CGPoint(x: x, y: y)) }}
            case "L":
                if let x = readDouble(), let y = readDouble() {{ path.addLine(to: CGPoint(x: x, y: y)) }}
            case "Z", "z":
                path.closeSubpath()
            default:
                break
            }}
        }}
        return path
    }}
}}
"""
    swift_path = SWIFT_KIT_DIR / "HanddrawnAssets.swift"
    swift_path.write_text(swift_code, "utf-8")
    return str(swift_path)


if __name__ == "__main__":
    w = export_web_kit()
    s = export_swift_kit()
    print(json.dumps({"web_kit": w, "swift_kit": s}, indent=2))
