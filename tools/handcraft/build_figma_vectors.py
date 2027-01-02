#!/usr/bin/env python3
"""Rebuild monochrome B&W hand-drawn assets and export pure-<path> QuietSketch wordmarks for Figma."""

from __future__ import annotations

import json
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
if str(HERE) not in sys.path:
    sys.path.insert(0, str(HERE))

import pathops

from build_components import build_all_components_and_widgets
from build_exports import export_swift_kit, export_web_kit
from build_fonts import build_any_glyph_path
from build_icons import build_all_icons
from build_illustrations import build_all_illustrations
from stroke_engine import INK_BLACK, path_to_svg_d, union_paths, wrap_svg

REPO_ROOT = HERE.parents[1]
ASSETS_DIR = REPO_ROOT / "assets" / "handdrawn"
WORDMARKS_DIR = ASSETS_DIR / "wordmarks"


def build_wordmark_svg(text: str, style: str = "ink", height_px: float = 48.0, seed: int = 2027) -> tuple[str, int, int]:
    """Build a tightly-bounded pure-<path> SVG wordmark using our custom QuietSketch glyph engine."""
    scale = height_px / 1000.0
    parts: list[pathops.Path] = []
    cx = 0.0
    for idx, ch in enumerate(text):
        if ch == " ":
            cx += 300.0
            continue
        gp, adv = build_any_glyph_path(ch, style=style, seed=seed + idx * 67, weight_mult=1.02)
        if gp.bounds is not None:
            shifted = gp.transform(scale, 0, 0, -scale, cx * scale, height_px * 0.86)
            parts.append(shifted)
        cx += adv * 0.96

    merged = union_paths(parts)
    if merged.bounds is None:
        return wrap_svg([], 10, 10), 10, 10
    x0, y0, x1, y1 = merged.bounds
    pad = 2.0
    w = int(round((x1 - x0) + pad * 2))
    h = int(round((y1 - y0) + pad * 2))
    merged = merged.transform(1, 0, 0, 1, pad - x0, pad - y0)
    d = path_to_svg_d(merged, rdp_eps=0.10, precision=2)
    svg = wrap_svg([f'<path d="{d}" fill="{INK_BLACK}"/>'], w, h)
    return svg, w, h


def main() -> None:
    wordmarks_only = "--wordmarks-only" in sys.argv
    if not wordmarks_only:
        build_all_icons()
        build_all_illustrations()
        build_all_components_and_widgets()
        export_web_kit()
        export_swift_kit()

    WORDMARKS_DIR.mkdir(parents=True, exist_ok=True)
    specs = {
        "wm-letter-title": ("致戴上耳机的你", "pencil", 44.0, 8101),
        "wm-empty-title": ("戴上耳机", "ink", 40.0, 8102),
        "wm-brand-title": ("Connector for Bose", "ink", 36.0, 8103),
        "wm-store-1": ("戴上就安静", "ink", 64.0, 8201),
        "wm-store-2": ("纯本地直连", "ink", 64.0, 8202),
        "wm-store-3": ("桌面与菜单栏秒切", "ink", 56.0, 8203),
        "wm-store-4": ("均衡与多点音源", "ink", 58.0, 8204),
    }
    wm_manifest: dict[str, dict[str, object]] = {}
    for slug, (txt, st, h, sd) in specs.items():
        svg, vw, vh = build_wordmark_svg(txt, style=st, height_px=h, seed=sd)
        p = WORDMARKS_DIR / f"{slug}.svg"
        p.write_text(svg, "utf-8")
        wm_manifest[slug] = {"text": txt, "width": vw, "height": vh, "svg": svg}

    (WORDMARKS_DIR / "wordmarks-manifest.json").write_text(
        json.dumps(wm_manifest, ensure_ascii=False, indent=2),
        "utf-8",
    )
    print(json.dumps({"wordmarks": list(wm_manifest.keys()), "status": "MONOCHROME_READY"}, ensure_ascii=False))


if __name__ == "__main__":
    main()
