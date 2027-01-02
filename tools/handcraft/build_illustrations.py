#!/usr/bin/env python3
"""Refined pure monochrome Brand Logos, AppIcons, 8 distinct Bose Form-Factor Illustrations
(mapped to all 108 products.json entries), 4 rich Onboarding User-Letter Vignettes, and
12 Pure Black/White Physical Letterpress Seals.

Crafted with industrial-design silhouette accuracy and HEYTEA '拙趣' single-ink artistry.
"""

from __future__ import annotations

import json
import math
import random
import sys
from pathlib import Path
from typing import Sequence

HERE = Path(__file__).resolve().parent
if str(HERE) not in sys.path:
    sys.path.insert(0, str(HERE))

from stroke_engine import (
    DARK_BG,
    DARK_INK,
    HAIRLINE_GRAY,
    INK_BLACK,
    INK_DARK_MUTED,
    PAPER_WARM,
    PAPER_WHITE,
    WASH_APRICOT,
    WASH_CREAM,
    WASH_MIST,
    WASH_SAGE,
    Pt,
    Stroke,
    arc_pts,
    chaikin_smooth,
    cubic_pts,
    make_rough_fill_capsule_path,
    make_rough_wash_rect_path,
    make_wobbly_box_strokes,
    make_wobbly_capsule_strokes,
    make_wobbly_circle_strokes,
    make_wobbly_line,
    path_to_svg_d,
    poly_pts,
    polygon_to_path,
    render_svg_to_png,
    strokes_to_merged_path,
    union_paths,
    wrap_svg,
)
from stamp_generator import generate_letterpress_stamp

REPO_ROOT = HERE.parents[1]
ASSETS_DIR = REPO_ROOT / "assets" / "handdrawn"
BRAND_DIR = ASSETS_DIR / "brand"
DEVICES_DIR = ASSETS_DIR / "devices"
LETTER_DIR = ASSETS_DIR / "letter"
FONTS_DIR = ASSETS_DIR / "fonts"
PRODUCTS_JSON = REPO_ROOT / "internal" / "bmap" / "products_13_4_2.json"


def _ink_d(strokes: Sequence[Stroke], seed: int, hw: float = 2.5, style: str = "ink", wob: float = 0.78) -> str:
    p = strokes_to_merged_path(strokes, seed=seed, style=style, half_w=hw, wobble_scale=wob)
    return path_to_svg_d(p, rdp_eps=0.09, precision=2)


# ---------------------------------------------------------------------------
# 1. Pure Monochrome Brand Logos, AppIcons & macOS Menu Bar Template
# ---------------------------------------------------------------------------

def build_logo_listener_layers(ink: str = INK_BLACK, wash: str = WASH_CREAM, draft: str = INK_DARK_MUTED) -> list[str]:
    """Primary Brand Mark (512x512 coordinate space):
    Refined HEYTEA '阿喜' zen side-profile listener:
    - Parallel cushioned headband arch (even thickness at the crown, tapering into a clean yoke pivot)
    - Balanced facial proportions (gentle forehead, crisp petite nose, subtle upper/lower lip turn,
      rounded chin, graceful diagonal jawline & neck)
    - Seamless tilted plush over-ear cup + two calm acoustic breath ripples.
    """
    elems: list[str] = []

    # 1. Subtle neutral monochrome ink-wash inside the earcup shell & headband pad
    cup_wash = polygon_to_path(arc_pts(282, 276, 46, 66, 0, 360, steps=34, rot_deg=10)[:-1])
    elems.append(f'<path d="{path_to_svg_d(cup_wash, precision=1)}" fill="{wash}"/>')

    # 2. Delicate 6B graphite outer acoustic whisper arc (zero crown clutter!)
    draft_strokes: list[Stroke] = [
        arc_pts(366, 276, 48, 70, -34, 34, steps=16, rot_deg=6),
    ]
    d_draft = _ink_d(draft_strokes, seed=20270802, hw=2.0, style="pencil", wob=0.95)
    elems.append(f'<path d="{d_draft}" fill="{draft}" fill-opacity="0.26"/>')

    # 3. Main single-ink confident brush lines
    # A) Forehead smoothly rising to meet front of headband + petite nose + subtle lips + rounded chin + jaw
    forehead = cubic_pts((246, 128), (200, 142), (176, 180), (172, 222))
    nose_and_lips = chaikin_smooth([
        (172, 222), (144, 266), (147, 280), (168, 286),
        (162, 304), (168, 316), (162, 330),
        (166, 358), (186, 372), (226, 364),
    ], iterations=2)
    front_neck = cubic_pts((208, 369), (214, 392), (216, 410), (216, 426))

    # B) Back hair crown emerging cleanly behind headband -> stopping at earcup -> smooth nape below earcup
    back_crown = cubic_pts((302, 138), (344, 168), (350, 218), (324, 250))
    nape_sweep = cubic_pts((306, 336), (298, 368), (294, 398), (292, 426))

    # C) Peaceful closed eyelid + subtle relaxed smile corner
    closed_eye = cubic_pts((186, 236), (198, 247), (214, 246), (224, 235))
    calm_smile = cubic_pts((168, 316), (182, 321), (195, 317), (203, 309))

    # D) Parallel cushioned headband arch (even thickness across the crown) + yoke stem
    band_outer = cubic_pts((248, 120), (278, 104), (308, 136), (296, 200))
    band_inner = cubic_pts((246, 138), (268, 126), (288, 148), (278, 200))
    band_cap = cubic_pts((248, 120), (242, 124), (242, 134), (246, 138))
    yoke_stem = poly_pts([(286, 198), (284, 212)])

    # E) Seamless closed tilted oval earcup + inner plush cushion ring
    earcup_outer = arc_pts(280, 276, 46, 66, 0, 360, steps=40, rot_deg=10)
    earcup_inner = arc_pts(280, 276, 23, 40, 0, 360, steps=32, rot_deg=10)

    # F) Two calm acoustic ripples
    wave_1 = arc_pts(340, 276, 24, 38, -40, 40, steps=16, rot_deg=6)
    wave_2 = arc_pts(356, 276, 38, 56, -36, 36, steps=18, rot_deg=6)

    ink_strokes = [
        forehead, nose_and_lips, front_neck,
        back_crown, nape_sweep,
        closed_eye, calm_smile,
        band_outer, band_inner, band_cap, yoke_stem,
        earcup_outer, earcup_inner,
        wave_1, wave_2,
    ]
    d_ink = _ink_d(ink_strokes, seed=20270815, hw=7.0, style="ink", wob=0.64)
    elems.append(f'<path d="{d_ink}" fill="{ink}"/>')
    return elems


def build_logo_headphone_mark_path(size_box: float = 512.0, hw: float = 15.0) -> str:
    """Secondary Brand & macOS Menu Bar Mark:
    Architectural, iconic hand-drawn over-ear headphone silhouette (tall graceful arch,
    inward-angled plush oval cups, yoke ticks — zero goofy smiley face!).
    Crisp from 16x16 / 18x18 macOS status bar up to 512x512.
    """
    sc = size_box / 512.0
    def xf(pts: Sequence[Pt]) -> Stroke:
        return [(x * sc, y * sc) for x, y in pts]

    is_tiny = size_box <= 48.0
    strokes = [
        # Tall, well-proportioned headband arch
        xf(cubic_pts((120, 266), (112, 74), (400, 74), (392, 266))),
        # Left & right tilted oval earcups (closed seamless rings)
        xf(arc_pts(136, 318, 42, 72, 0, 360, steps=36, rot_deg=-12)),
        xf(arc_pts(376, 318, 42, 72, 0, 360, steps=36, rot_deg=12)),
    ]
    if not is_tiny:
        # Padded inner headband cushion + inner earcup cushion arcs at larger display sizes
        strokes.extend([
            xf(cubic_pts((174, 146), (220, 108), (292, 108), (338, 146))),
            xf(arc_pts(144, 318, 19, 44, -75, 75, steps=18, rot_deg=-12)),
            xf(arc_pts(368, 318, 19, 44, 105, 255, steps=18, rot_deg=12)),
        ])

    p = strokes_to_merged_path(
        strokes,
        seed=20270822,
        style="micro" if is_tiny else "ink",
        half_w=hw * sc,
        wobble_scale=0.58 if is_tiny else 0.68,
    )
    return path_to_svg_d(p, rdp_eps=0.04 * sc, precision=2)


def build_logo_earcup_seal_svg() -> str:
    """Third Editorial Emblem (256x256): Hand-drawn double-ring monogram seal with cushioned headphones."""
    rng = random.Random(20270819)
    outer_ring = make_wobbly_circle_strokes(128, 128, 102, rng)
    inner_ring = [
        arc_pts(128, 128, 90, 90, -75, 165, steps=28),
        arc_pts(128, 128, 90, 90, 182, 272, steps=16),
    ]
    emblem_strokes = [
        *outer_ring,
        cubic_pts((78, 134), (76, 60), (180, 60), (178, 134)),
        cubic_pts((98, 90), (114, 73), (142, 73), (158, 90)),
        arc_pts(84, 152, 17, 29, 0, 360, steps=26, rot_deg=-12),
        arc_pts(90, 152, 8, 17, -70, 70, steps=14, rot_deg=-12),
        arc_pts(172, 152, 17, 29, 0, 360, steps=26, rot_deg=12),
        arc_pts(166, 152, 8, 17, 110, 250, steps=14, rot_deg=12),
    ]
    d_main = _ink_d(emblem_strokes, seed=20270819, hw=3.6, style="ink", wob=0.70)
    d_thin = _ink_d(inner_ring, seed=20270821, hw=1.6, style="ink", wob=0.80)
    wash_l = polygon_to_path(arc_pts(84, 152, 15, 26, 0, 360, steps=20, rot_deg=-12)[:-1])
    wash_r = polygon_to_path(arc_pts(172, 152, 15, 26, 0, 360, steps=20, rot_deg=12)[:-1])
    return wrap_svg([
        f'<path d="{path_to_svg_d(wash_l, precision=1)}" fill="{WASH_CREAM}"/>',
        f'<path d="{path_to_svg_d(wash_r, precision=1)}" fill="{WASH_CREAM}"/>',
        f'<path d="{d_thin}" fill="{INK_DARK_MUTED}"/>',
        f'<path d="{d_main}" fill="{INK_BLACK}"/>',
    ], 256, 256)


def export_brand_and_appicons() -> dict[str, str]:
    BRAND_DIR.mkdir(parents=True, exist_ok=True)
    ios_set = BRAND_DIR / "ios-AppIcon.appiconset"
    mac_set = BRAND_DIR / "macos-AppIcon.appiconset"
    ios_set.mkdir(parents=True, exist_ok=True)
    mac_set.mkdir(parents=True, exist_ok=True)

    svg_light = wrap_svg(build_logo_listener_layers(INK_BLACK, WASH_CREAM, INK_DARK_MUTED), 512, 512, bg=PAPER_WHITE)
    svg_dark = wrap_svg(build_logo_listener_layers(DARK_INK, "#242424", "#8A8A8A"), 512, 512, bg=DARK_BG)
    svg_tinted = wrap_svg(build_logo_listener_layers("#FFFFFF", "#383838", "#B0B0B0"), 512, 512, bg="#000000")
    svg_transparent = wrap_svg(build_logo_listener_layers(INK_BLACK, WASH_CREAM, INK_DARK_MUTED), 512, 512)

    (BRAND_DIR / "logo-listener.svg").write_text(svg_transparent, "utf-8")
    (BRAND_DIR / "logo-listener-light.svg").write_text(svg_light, "utf-8")
    (BRAND_DIR / "logo-listener-dark.svg").write_text(svg_dark, "utf-8")

    hp_d_512 = build_logo_headphone_mark_path(512.0, hw=15.5)
    hp_svg = wrap_svg([f'<path d="{hp_d_512}" fill="{INK_BLACK}"/>'], 512, 512)
    (BRAND_DIR / "logo-headphone-mark.svg").write_text(hp_svg, "utf-8")
    (BRAND_DIR / "favicon.svg").write_text(
        wrap_svg([f'<path d="{hp_d_512}" fill="{INK_BLACK}"/>'], 512, 512, bg=PAPER_WHITE, bg_radius=112),
        "utf-8",
    )
    (BRAND_DIR / "logo-earcup-seal.svg").write_text(build_logo_earcup_seal_svg(), "utf-8")

    render_svg_to_png(svg_light, ios_set / "AppIcon.png", 1024, 1024)
    render_svg_to_png(svg_dark, ios_set / "AppIcon-Dark.png", 1024, 1024)
    render_svg_to_png(svg_tinted, ios_set / "AppIcon-Tinted.png", 1024, 1024)
    render_svg_to_png(svg_light, BRAND_DIR / "web-icon-512.png", 512, 512)

    ios_contents = {
        "images": [
            {"filename": "AppIcon.png", "idiom": "universal", "platform": "ios", "size": "1024x1024"},
            {
                "appearances": [{"appearance": "luminosity", "value": "dark"}],
                "filename": "AppIcon-Dark.png",
                "idiom": "universal",
                "platform": "ios",
                "size": "1024x1024",
            },
            {
                "appearances": [{"appearance": "luminosity", "value": "tinted"}],
                "filename": "AppIcon-Tinted.png",
                "idiom": "universal",
                "platform": "ios",
                "size": "1024x1024",
            },
        ],
        "info": {"author": "xcode", "version": 1},
    }
    (ios_set / "Contents.json").write_text(json.dumps(ios_contents, indent=2), "utf-8")

    mac_inner = "\n".join([
        f'<rect x="100" y="100" width="824" height="824" rx="185" ry="185" fill="{PAPER_WHITE}" stroke="{HAIRLINE_GRAY}" stroke-width="6"/>',
        '<g transform="translate(116, 116) scale(1.546875)">',
        *build_logo_listener_layers(INK_BLACK, WASH_CREAM, INK_DARK_MUTED),
        '</g>',
    ])
    mac_svg = wrap_svg([mac_inner], 1024, 1024)
    (BRAND_DIR / "macos-icon-master.svg").write_text(mac_svg, "utf-8")
    for sz in (16, 32, 64, 128, 256, 512, 1024):
        render_svg_to_png(mac_svg, mac_set / f"icon_{sz}.png", sz, sz)
    render_svg_to_png(mac_svg, mac_set / "AppIcon.png", 1024, 1024)

    mac_contents = {
        "images": [
            {"filename": "icon_16.png", "idiom": "mac", "scale": "1x", "size": "16x16"},
            {"filename": "icon_32.png", "idiom": "mac", "scale": "2x", "size": "16x16"},
            {"filename": "icon_32.png", "idiom": "mac", "scale": "1x", "size": "32x32"},
            {"filename": "icon_64.png", "idiom": "mac", "scale": "2x", "size": "32x32"},
            {"filename": "icon_128.png", "idiom": "mac", "scale": "1x", "size": "128x128"},
            {"filename": "icon_256.png", "idiom": "mac", "scale": "2x", "size": "128x128"},
            {"filename": "icon_256.png", "idiom": "mac", "scale": "1x", "size": "256x256"},
            {"filename": "icon_512.png", "idiom": "mac", "scale": "2x", "size": "256x256"},
            {"filename": "icon_512.png", "idiom": "mac", "scale": "1x", "size": "512x512"},
            {"filename": "icon_1024.png", "idiom": "mac", "scale": "2x", "size": "512x512"},
        ],
        "info": {"author": "xcode", "version": 1},
    }
    (mac_set / "Contents.json").write_text(json.dumps(mac_contents, indent=2), "utf-8")

    mb_d = build_logo_headphone_mark_path(18.0, hw=22.5)
    mb_svg = wrap_svg([f'<path d="{mb_d}" fill="#000000"/>'], 18, 18)
    (BRAND_DIR / "MenuBarTemplate.svg").write_text(mb_svg, "utf-8")
    render_svg_to_png(mb_svg, BRAND_DIR / "MenuBarTemplate.png", 18, 18)
    render_svg_to_png(mb_svg, BRAND_DIR / "MenuBarTemplate@2x.png", 36, 36)

    return {
        "logo_listener": str(BRAND_DIR / "logo-listener.svg"),
        "logo_headphone": str(BRAND_DIR / "logo-headphone-mark.svg"),
        "ios_appiconset": str(ios_set),
        "macos_appiconset": str(mac_set),
        "menubar_template": str(BRAND_DIR / "MenuBarTemplate@2x.png"),
    }


# ---------------------------------------------------------------------------
# 2. Eight Industrial-Design-Accurate Bose Form-Factor Illustrations (320x240)
# ---------------------------------------------------------------------------

def _device_svg(
    wash_paths: Sequence[tuple[str, str]],
    draft_strokes: Sequence[Stroke],
    ink_strokes: Sequence[Stroke],
    seed: int,
    hw: float = 2.35,
) -> tuple[str, dict[str, object]]:
    elems: list[str] = []
    wash_layers = []
    for d_w, col in wash_paths:
        if d_w:
            elems.append(f'<path d="{d_w}" fill="{col}"/>')
            wash_layers.append({"d": d_w, "fill": col})

    d_draft = _ink_d(draft_strokes, seed=seed + 11, hw=1.15, style="pencil", wob=1.05) if draft_strokes else ""
    if d_draft:
        elems.append(f'<path d="{d_draft}" fill="{INK_DARK_MUTED}" fill-opacity="0.30"/>')

    d_ink = _ink_d(ink_strokes, seed=seed + 29, hw=hw, style="ink", wob=0.72)
    elems.append(f'<path d="{d_ink}" fill="{INK_BLACK}"/>')
    return wrap_svg(elems, 320, 240), {
        "viewBox": "0 0 320 240",
        "washes": wash_layers,
        "draft": d_draft,
        "ink": d_ink,
    }


def build_all_device_illustrations() -> tuple[dict[str, dict[str, object]], dict[str, str]]:
    DEVICES_DIR.mkdir(parents=True, exist_ok=True)
    rng = random.Random(20270900)
    catalog: dict[str, dict[str, object]] = {}

    # 1. over-ear-classic (QC35 / QC35 II / QC45 / QC Headphones):
    # Distinct stepped cushioned headband, forked C-yokes gripping outer cup pivots, stepped outer acoustic oval!
    w_l = path_to_svg_d(polygon_to_path(arc_pts(100, 154, 29, 48, 0, 360, steps=28, rot_deg=-10)[:-1]), precision=1)
    w_r = path_to_svg_d(polygon_to_path(arc_pts(220, 154, 29, 48, 0, 360, steps=28, rot_deg=10)[:-1]), precision=1)
    svg, data = _device_svg(
        [(w_l, WASH_CREAM), (w_r, WASH_CREAM)],
        draft_strokes=[
            arc_pts(160, 114, 88, 92, 198, 342, steps=26),
            poly_pts([(64, 210), (256, 210)]),
        ],
        ink_strokes=[
            # Thick cushioned headband top + slider step transitions at x=84 and x=236
            cubic_pts((84, 108), (88, 18), (232, 18), (236, 108)),
            cubic_pts((100, 104), (108, 38), (212, 38), (220, 104)),
            poly_pts([(82, 108), (102, 106)]),
            poly_pts([(218, 106), (238, 108)]),
            # Classic forked C-yokes wrapping around upper cup sides to mid-cup pivot dots
            cubic_pts((90, 108), (68, 122), (66, 152), (76, 162)),
            cubic_pts((230, 108), (252, 122), (254, 152), (244, 162)),
            # Left & right oval earcups + inner plush cushion + classic QC stepped outer cap ridge
            arc_pts(100, 154, 30, 49, 0, 360, steps=36, rot_deg=-10),
            arc_pts(112, 154, 16, 36, -78, 78, steps=20, rot_deg=-10),
            arc_pts(92, 154, 16, 32, 105, 255, steps=18, rot_deg=-10),
            arc_pts(220, 154, 30, 49, 0, 360, steps=36, rot_deg=10),
            arc_pts(208, 154, 16, 36, 102, 258, steps=20, rot_deg=10),
            arc_pts(228, 154, 16, 32, -75, 75, steps=18, rot_deg=10),
        ],
        seed=20270901,
    )
    (DEVICES_DIR / "over-ear-classic.svg").write_text(svg, "utf-8")
    catalog["over-ear-classic"] = {"label": "Classic Over-Ear (QC35 / QC45 / QC)", **data}

    # 2. over-ear-ultra (QC Ultra / QC Ultra 2 HP):
    # Sleek modern inward-cantilevered aluminum L-arms + smooth seamless sculpted earcups + raised volume touch strip!
    wu_l = path_to_svg_d(polygon_to_path(arc_pts(112, 156, 30, 49, 0, 360, steps=28, rot_deg=-20)[:-1]), precision=1)
    wu_r = path_to_svg_d(polygon_to_path(arc_pts(208, 156, 30, 49, 0, 360, steps=28, rot_deg=20)[:-1]), precision=1)
    svg, data = _device_svg(
        [(wu_l, WASH_MIST), (wu_r, WASH_MIST)],
        draft_strokes=[
            arc_pts(160, 118, 80, 90, 200, 340, steps=24),
            poly_pts([(68, 210), (252, 210)]),
        ],
        ink_strokes=[
            # Smooth modern headband + sleek offset aluminum L-hinge stems entering top-center of inward-angled cups
            cubic_pts((90, 100), (90, 20), (230, 20), (230, 100)),
            cubic_pts((106, 96), (114, 40), (206, 40), (214, 96)),
            chaikin_smooth([(98, 98), (94, 114), (104, 118)], 1),
            chaikin_smooth([(222, 98), (226, 114), (216, 118)], 1),
            # Stronger 20-deg inward tilt like QC Ultra's ergonomic stance + uninterrupted smooth outer shell
            arc_pts(112, 156, 31, 49, 0, 360, steps=36, rot_deg=-20),
            arc_pts(124, 152, 15, 35, -75, 75, steps=20, rot_deg=-20),
            arc_pts(208, 156, 31, 49, 0, 360, steps=36, rot_deg=20),
            arc_pts(196, 152, 15, 35, 105, 255, steps=20, rot_deg=20),
            # Raised capacitive volume strip on lower-back right cup
            poly_pts([(228, 144), (218, 174)]),
        ],
        seed=20270902,
    )
    (DEVICES_DIR / "over-ear-ultra.svg").write_text(svg, "utf-8")
    catalog["over-ear-ultra"] = {"label": "Ultra Over-Ear (QC Ultra / Ultra 2)", **data}

    # 3. over-ear-700 (NC 700):
    # Unmistakable thin continuous stainless-steel wire headband sliding down through diagonal slots on the outer cups!
    w7_l = path_to_svg_d(polygon_to_path(arc_pts(106, 152, 28, 48, 0, 360, steps=28, rot_deg=-18)[:-1]), precision=1)
    w7_r = path_to_svg_d(polygon_to_path(arc_pts(214, 152, 28, 48, 0, 360, steps=28, rot_deg=18)[:-1]), precision=1)
    svg, data = _device_svg(
        [(w7_l, WASH_CREAM), (w7_r, WASH_CREAM)],
        draft_strokes=[poly_pts([(70, 210), (250, 210)])],
        ink_strokes=[
            # Continuous slender monobody steel arch piercing all the way down the outer centerline of both angled cups
            # (Apex of cubic (92,178),(68,14),(252,14),(228,178) sits at y=55; under-pad sits right underneath at y=63!)
            cubic_pts((92, 178), (68, 14), (252, 14), (228, 178)),
            cubic_pts((114, 74), (142, 58), (178, 58), (206, 74)),
            arc_pts(106, 152, 29, 49, 0, 360, steps=36, rot_deg=-18),
            arc_pts(214, 152, 29, 49, 0, 360, steps=36, rot_deg=18),
            # Diagonal slot collar where the steel rod slides into the cup face
            poly_pts([(90, 146), (102, 150)]),
            poly_pts([(218, 150), (230, 146)]),
            arc_pts(117, 150, 13, 33, -72, 72, steps=18, rot_deg=-18),
            arc_pts(203, 150, 13, 33, 108, 252, steps=18, rot_deg=18),
        ],
        seed=20270903,
    )
    (DEVICES_DIR / "over-ear-700.svg").write_text(svg, "utf-8")
    catalog["over-ear-700"] = {"label": "NC 700 Headphones", **data}

    # 4. earbuds-in-ear (QC Earbuds / II / Ultra / Ultra 2 + Pebble Case):
    # True sculpted Bose QC Ultra Earbuds (vertical pill touch stem + oval acoustic chamber + soft ear-tip + wing fin)
    # with clean separation between left & right earbuds alongside the rounded pocket charging case!
    wc_case = path_to_svg_d(make_rough_wash_rect_path(190, 62, 92, 124, rng, radius=28), precision=1)
    wc_b1 = path_to_svg_d(make_rough_fill_capsule_path(46, 98, 24, 68, rng, jitter=0.8), precision=1)
    wc_b2 = path_to_svg_d(make_rough_fill_capsule_path(144, 98, 24, 68, rng, jitter=0.8), precision=1)
    svg, data = _device_svg(
        [(wc_case, WASH_CREAM), (wc_b1, WASH_SAGE), (wc_b2, WASH_SAGE)],
        draft_strokes=[poly_pts([(38, 202), (288, 202)])],
        ink_strokes=[
            # Left QC Ultra Earbud: vertical pill touch stem + seamless inner acoustic chamber + silicone ear-tip + wing
            *make_wobbly_capsule_strokes(46, 98, 24, 68, rng, breathe=0.5),
            arc_pts(70, 122, 14, 16, -92, 92, steps=16),
            arc_pts(85, 122, 6, 10, -88, 88, steps=12),
            cubic_pts((52, 98), (50, 82), (66, 82), (70, 98)),
            poly_pts([(58, 114), (58, 146)]),
            # Right QC Ultra Earbud (exact horizontal mirror across x=107)
            *make_wobbly_capsule_strokes(144, 98, 24, 68, rng, breathe=0.5),
            arc_pts(144, 122, 14, 16, 88, 272, steps=16),
            arc_pts(129, 122, 6, 10, 92, 268, steps=12),
            cubic_pts((162, 98), (164, 82), (148, 82), (144, 98)),
            poly_pts([(156, 114), (156, 146)]),
            # Sculpted Bose charging case with lid split, concave thumb recess & LED dot
            *make_wobbly_box_strokes(188, 60, 94, 126, rng, radius=28, breathe=1.0),
            poly_pts([(190, 108), (218, 108)]),
            cubic_pts((218, 108), (224, 115), (246, 115), (252, 108)),
            poly_pts([(252, 108), (280, 108)]),
            [(235, 134)],
        ],
        seed=20270904,
    )
    (DEVICES_DIR / "earbuds-in-ear.svg").write_text(svg, "utf-8")
    catalog["earbuds-in-ear"] = {"label": "In-Ear Earbuds & Case (QC / Ultra / Sport)", **data}

    # 5. earbuds-open-clip (Ultra Open Earbuds 1 / 2 — G-cuff clip pair)
    wo_1 = path_to_svg_d(make_rough_wash_rect_path(108, 86, 30, 74, rng, radius=14), precision=1)
    wo_2 = path_to_svg_d(make_rough_wash_rect_path(182, 86, 30, 74, rng, radius=14), precision=1)
    wo_s1 = path_to_svg_d(polygon_to_path(arc_pts(78, 126, 20, 22, 0, 360, steps=20)[:-1]), precision=1)
    wo_s2 = path_to_svg_d(polygon_to_path(arc_pts(242, 126, 20, 22, 0, 360, steps=20)[:-1]), precision=1)
    svg, data = _device_svg(
        [(wo_1, WASH_APRICOT), (wo_2, WASH_APRICOT), (wo_s1, WASH_CREAM), (wo_s2, WASH_CREAM)],
        draft_strokes=[
            cubic_pts((58, 66), (48, 126), (62, 184), (90, 192)),
            cubic_pts((262, 66), (272, 126), (258, 184), (230, 192)),
        ],
        ink_strokes=[
            arc_pts(78, 124, 19, 21, 0, 360, steps=26),
            poly_pts([(72, 120), (84, 120)]),
            *make_wobbly_box_strokes(108, 86, 28, 72, rng, radius=13, breathe=0.8),
            poly_pts([(116, 82), (128, 82)]),
            cubic_pts((74, 144), (78, 178), (124, 180), (126, 158)),
            cubic_pts((88, 141), (92, 164), (112, 165), (114, 156)),
            arc_pts(242, 124, 19, 21, 0, 360, steps=26),
            poly_pts([(236, 120), (248, 120)]),
            *make_wobbly_box_strokes(184, 86, 28, 72, rng, radius=13, breathe=0.8),
            poly_pts([(192, 82), (204, 82)]),
            cubic_pts((246, 144), (242, 178), (196, 180), (194, 158)),
            cubic_pts((232, 141), (228, 164), (208, 165), (206, 156)),
        ],
        seed=20270905,
    )
    (DEVICES_DIR / "earbuds-open-clip.svg").write_text(svg, "utf-8")
    catalog["earbuds-open-clip"] = {"label": "Open-Ear Cuff Earbuds (Ultra Open)", **data}

    # 6. audio-frames (Bose Frames Alto / Tenor):
    # Proper pantoscopic tapered sunglasses lenses, sculpted keyhole bridge, corner end-pieces, and clean perspective audio temples!
    l_lens_pts = chaikin_smooth([(62, 108), (142, 108), (136, 164), (70, 164), (62, 108)], iterations=2)
    r_lens_pts = chaikin_smooth([(178, 108), (258, 108), (250, 164), (184, 164), (178, 108)], iterations=2)
    wf_l = path_to_svg_d(polygon_to_path(l_lens_pts[:-1]), precision=1)
    wf_r = path_to_svg_d(polygon_to_path(r_lens_pts[:-1]), precision=1)
    svg, data = _device_svg(
        [(wf_l, WASH_MIST), (wf_r, WASH_MIST)],
        draft_strokes=[poly_pts([(48, 184), (272, 184)])],
        ink_strokes=[
            # Outer sculpted acetate frame front (brow sweep + keyhole nose bridge + tapered rims)
            cubic_pts((50, 104), (112, 98), (142, 102), (148, 106)),
            cubic_pts((148, 106), (156, 104), (164, 104), (172, 106)),
            cubic_pts((172, 106), (178, 102), (208, 98), (270, 104)),
            l_lens_pts,
            r_lens_pts,
            cubic_pts((143, 124), (152, 114), (168, 114), (177, 124)),
            # Corner hinge lugs
            poly_pts([(50, 104), (50, 116), (62, 118)]),
            poly_pts([(270, 104), (270, 116), (258, 118)]),
            # Thickened Bose acoustic speaker temples receding cleanly back + downward ear tips
            chaikin_smooth([(54, 103), (86, 62), (126, 60), (136, 74), (126, 76), (92, 74), (66, 104)], 1),
            chaikin_smooth([(266, 103), (234, 62), (194, 60), (184, 74), (194, 76), (228, 74), (254, 104)], 1),
            poly_pts([(84, 70), (100, 68)]),
            poly_pts([(236, 70), (220, 68)]),
        ],
        seed=20270906,
    )
    (DEVICES_DIR / "audio-frames.svg").write_text(svg, "utf-8")
    catalog["audio-frames"] = {"label": "Audio Sunglasses (Bose Frames)", **data}

    # 7. neckband (QuietControl 30 / Hearphones / SoundWear)
    wn_l = path_to_svg_d(polygon_to_path(arc_pts(130, 174, 12, 14, 0, 360, steps=18)[:-1]), precision=1)
    wn_r = path_to_svg_d(polygon_to_path(arc_pts(190, 174, 12, 14, 0, 360, steps=18)[:-1]), precision=1)
    wn_band = path_to_svg_d(make_rough_fill_capsule_path(124, 42, 72, 16, rng), precision=1)
    svg, data = _device_svg(
        [(wn_band, WASH_CREAM), (wn_l, WASH_SAGE), (wn_r, WASH_SAGE)],
        draft_strokes=[arc_pts(160, 110, 84, 70, 195, 345, steps=22)],
        ink_strokes=[
            arc_pts(160, 110, 74, 62, 168, 372, steps=32),
            arc_pts(160, 112, 58, 48, 168, 372, steps=28),
            cubic_pts((88, 123), (88, 136), (103, 134), (103, 122)),
            cubic_pts((232, 123), (232, 136), (217, 134), (217, 122)),
            cubic_pts((95, 134), (94, 178), (114, 186), (122, 174)),
            cubic_pts((225, 134), (226, 178), (206, 186), (198, 174)),
            arc_pts(128, 170, 11, 13, 0, 360, steps=20, rot_deg=-18),
            arc_pts(139, 168, 5, 8, -80, 80, steps=10),
            arc_pts(192, 170, 11, 13, 0, 360, steps=20, rot_deg=18),
            arc_pts(181, 168, 5, 8, 100, 260, steps=10),
        ],
        seed=20270907,
    )
    (DEVICES_DIR / "neckband.svg").write_text(svg, "utf-8")
    catalog["neckband"] = {"label": "Neckband & Collar (QC30 / Hearphones / SoundWear)", **data}

    # 8. portable-speaker (SoundLink Flex / Max / Micro / Home):
    # Sleek stadium-pill body + micro-perforated stippled acoustic grille matrix + recessed top controls + woven loop!
    ws = path_to_svg_d(make_rough_fill_capsule_path(56, 80, 194, 90, rng, jitter=1.0), precision=1)
    grille_dots: list[Stroke] = []
    for gx in range(96, 218, 15):
        for gy in range(108, 148, 13):
            offset = 7 if ((gy - 108) // 13) % 2 == 1 else 0
            if gx + offset <= 212:
                grille_dots.append([(float(gx + offset), float(gy))])
    svg, data = _device_svg(
        [(ws, WASH_SAGE)],
        draft_strokes=[
            arc_pts(153, 58, 36, 14, 200, 340, steps=16),
            poly_pts([(48, 186), (272, 186)]),
        ],
        ink_strokes=[
            # Stadium-pill SoundLink Flex silhouette + inner recessed acoustic grille capsule + woven fabric utility loop
            *make_wobbly_capsule_strokes(54, 78, 196, 92, rng, breathe=1.0),
            *make_wobbly_capsule_strokes(72, 94, 160, 60, rng, breathe=0.8),
            chaikin_smooth([(250, 112), (272, 112), (272, 136), (250, 136)], 1),
            poly_pts([(260, 114), (260, 134)]),
            # Tactile top silicone button recesses
            poly_pts([(104, 76), (114, 76)]),
            poly_pts([(128, 76), (138, 76)]),
            poly_pts([(150, 76), (166, 76)]),
            poly_pts([(178, 76), (188, 76)]),
            *grille_dots,
        ],
        seed=20270908,
    )
    (DEVICES_DIR / "portable-speaker.svg").write_text(svg, "utf-8")
    catalog["portable-speaker"] = {"label": "Portable & Home Speakers (SoundLink / Home)", **data}

    # Map all 108 entries in internal/bmap/products_13_4_2.json deterministically
    product_map: dict[str, dict[str, object]] = {}
    if PRODUCTS_JSON.exists():
        raw_products = json.loads(PRODUCTS_JSON.read_text("utf-8")).get("products", [])
        for item in raw_products:
            name = (item.get("name") or "").lower()
            orig = (item.get("originalName") or "").lower()
            pid_hex = item.get("productIdHex") or "0x0000"
            ble_val = item.get("bleValue")
            key = f"{pid_hex}:{item.get('name')}"

            if "700" in orig and "soundbar" not in orig:
                illust = "over-ear-700"
            elif "frames" in orig or name in ("celine", "celineii", "olivia", "vedder"):
                illust = "audio-frames"
            elif "open" in orig or "hook" in name or name.startswith(("serena", "aubrey", "spice")):
                illust = "earbuds-open-clip"
            elif any(k in orig for k in ("quietcontrol", "hearphones", "soundwear")) or name in ("powder", "kleos", "stetson", "beaniedev"):
                illust = "neckband"
            elif any(k in orig for k in ("earbuds", "soundsport", "hearing", "budlite", "case")) or any(
                k in name for k in ("case", "left", "right", "smalls", "scotty", "edith", "lando", "revel", "levi", "brussels")
            ):
                illust = "earbuds-in-ear"
            elif any(k in orig for k in ("soundlink", "revolve", "speaker", "soundbar", "subwoofer", "amplifier", "l1 pro", "s1 pro", "bosebuild", "sl ")):
                illust = "portable-speaker"
            elif "ultra" in orig or name in ("lonestarr", "wolverine"):
                illust = "over-ear-ultra"
            else:
                illust = "over-ear-classic"

            product_map[key] = {
                "name": item.get("name"),
                "originalName": item.get("originalName"),
                "productId": item.get("productId"),
                "productIdHex": pid_hex,
                "bleValue": ble_val,
                "illustration": illust,
            }

    (DEVICES_DIR / "devices-manifest.json").write_text(json.dumps(catalog, ensure_ascii=False, indent=2), "utf-8")
    (DEVICES_DIR / "product-illustration-map.json").write_text(json.dumps(product_map, ensure_ascii=False, indent=2), "utf-8")
    return catalog, {k: str(v["illustration"]) for k, v in product_map.items()}


# ---------------------------------------------------------------------------
# 3. Four Editorial Onboarding Vignettes + 12 Pure Monochrome Letterpress Seals
# ---------------------------------------------------------------------------

def build_letter_illustrations_and_stamps() -> dict[str, str]:
    LETTER_DIR.mkdir(parents=True, exist_ok=True)
    rng = random.Random(20271100)
    outputs: dict[str, str] = {}

    # Vignette 1: System Settings Bluetooth pairing first (360x220)
    # Detailed hand-drawn smartphone with top speaker notch, settings list rows, active BT switch, and paired headphones!
    w1_phone = path_to_svg_d(make_rough_wash_rect_path(56, 28, 126, 166, rng, radius=20), precision=1)
    w1_pill = path_to_svg_d(make_rough_fill_capsule_path(126, 72, 40, 20, rng), precision=1)
    w1_cup1 = path_to_svg_d(polygon_to_path(arc_pts(254, 134, 14, 24, 0, 360, steps=20, rot_deg=-10)[:-1]), precision=1)
    w1_cup2 = path_to_svg_d(polygon_to_path(arc_pts(314, 134, 14, 24, 0, 360, steps=20, rot_deg=10)[:-1]), precision=1)
    s1_ink = [
        # Phone frame, top speaker pill, bottom home bar, inner screen divider & paired device row
        *make_wobbly_box_strokes(52, 24, 130, 170, rng, radius=20, breathe=1.0),
        poly_pts([(104, 38), (130, 38)]),
        poly_pts([(100, 180), (134, 180)]),
        # Row 1: Bluetooth rune + active pill switch
        poly_pts([(76, 68), (76, 96)]),
        chaikin_smooth([(69, 74), (84, 88), (76, 96)], 1),
        chaikin_smooth([(76, 68), (84, 76), (69, 90)], 1),
        *make_wobbly_capsule_strokes(126, 72, 40, 20, rng, breathe=0.6),
        *make_wobbly_circle_strokes(155, 82, 6.5, rng),
        make_wobbly_line((68, 108), (166, 108), rng, bow=0.5),
        # Row 2 & 3: Paired headphone row with checkmark
        poly_pts([(70, 128), (134, 128)]),
        chaikin_smooth([(148, 126), (154, 132), (164, 121)], 1),
        poly_pts([(70, 150), (118, 150)]),
        # Expressive curved connection arc + paired over-ear headphones on the right
        cubic_pts((194, 104), (212, 86), (226, 86), (240, 98)),
        chaikin_smooth([(233, 90), (242, 99), (231, 105)], 1),
        cubic_pts((252, 114), (252, 62), (316, 62), (316, 114)),
        cubic_pts((264, 96), (274, 74), (294, 74), (304, 96)),
        arc_pts(254, 134, 14, 24, 0, 360, steps=24, rot_deg=-10),
        arc_pts(314, 134, 14, 24, 0, 360, steps=24, rot_deg=10),
    ]
    svg1 = wrap_svg([
        f'<path d="{w1_phone}" fill="{WASH_CREAM}"/>',
        f'<path d="{w1_pill}" fill="{WASH_SAGE}"/>',
        f'<path d="{w1_cup1}" fill="{WASH_CREAM}"/><path d="{w1_cup2}" fill="{WASH_CREAM}"/>',
        f'<path d="{_ink_d(s1_ink, 20271101, hw=2.0)}" fill="{INK_BLACK}"/>',
    ], 360, 220)
    p1 = LETTER_DIR / "letter-step1-bluetooth.svg"
    p1.write_text(svg1, "utf-8")
    outputs["step1"] = str(p1)

    # Vignette 2: Direct local BLE parameter control (headphones -> acoustic pulse -> tactile mixer card)
    w2_hp1 = path_to_svg_d(polygon_to_path(arc_pts(64, 134, 15, 26, 0, 360, steps=22, rot_deg=-10)[:-1]), precision=1)
    w2_hp2 = path_to_svg_d(polygon_to_path(arc_pts(130, 134, 15, 26, 0, 360, steps=22, rot_deg=10)[:-1]), precision=1)
    w2_box = path_to_svg_d(make_rough_wash_rect_path(204, 38, 118, 144, rng, radius=18), precision=1)
    s2_ink = [
        cubic_pts((62, 112), (62, 54), (132, 54), (132, 112)),
        cubic_pts((74, 92), (86, 68), (108, 68), (120, 92)),
        arc_pts(64, 134, 15, 26, 0, 360, steps=26, rot_deg=-10),
        arc_pts(130, 134, 15, 26, 0, 360, steps=26, rot_deg=10),
        # Crisp acoustic waveform pulse between headphones and fader card
        chaikin_smooth([(152, 112), (164, 112), (170, 96), (178, 128), (184, 112), (194, 112)], 1),
        *make_wobbly_box_strokes(200, 34, 122, 148, rng, radius=18, breathe=1.0),
        # Top mode pills + 3 vertical EQ fader rails with hollow knobs
        *make_wobbly_capsule_strokes(216, 50, 42, 18, rng, breathe=0.5),
        *make_wobbly_capsule_strokes(266, 50, 42, 18, rng, breathe=0.5),
        poly_pts([(230, 84), (230, 102)]), poly_pts([(230, 118), (230, 162)]),
        poly_pts([(261, 84), (261, 124)]), poly_pts([(261, 140), (261, 162)]),
        poly_pts([(292, 84), (292, 96)]), poly_pts([(292, 112), (292, 162)]),
        *make_wobbly_circle_strokes(230, 110, 7.0, rng),
        *make_wobbly_circle_strokes(261, 132, 7.0, rng),
        *make_wobbly_circle_strokes(292, 104, 7.0, rng),
    ]
    svg2 = wrap_svg([
        f'<path d="{w2_hp1}" fill="{WASH_CREAM}"/><path d="{w2_hp2}" fill="{WASH_CREAM}"/>',
        f'<path d="{w2_box}" fill="{WASH_CREAM}"/>',
        f'<path d="{_ink_d(s2_ink, 20271102, hw=2.0)}" fill="{INK_BLACK}"/>',
    ], 360, 220)
    p2 = LETTER_DIR / "letter-step2-direct-tune.svg"
    p2.write_text(svg2, "utf-8")
    outputs["step2"] = str(p2)

    # Vignette 3: No Cloud & Untouched Firmware Chip Shield
    w3_cloud = path_to_svg_d(make_rough_wash_rect_path(50, 82, 104, 58, rng, radius=22), precision=1)
    w3_shield = path_to_svg_d(make_rough_wash_rect_path(206, 48, 98, 120, rng, radius=22), precision=1)
    s3_ink = [
        # Crossed-out cloud on the left
        cubic_pts((68, 140), (42, 140), (42, 102), (68, 98)),
        cubic_pts((68, 98), (78, 66), (126, 64), (138, 92)),
        cubic_pts((138, 92), (168, 92), (168, 140), (140, 140)),
        poly_pts([(68, 140), (140, 140)]),
        poly_pts([(54, 156), (154, 56)]),
        # Protective shield containing an untouched firmware microchip with pins & checkmark!
        chaikin_smooth([(255, 38), (310, 60), (304, 124), (255, 180), (206, 124), (200, 60), (255, 38)], 1),
        *make_wobbly_box_strokes(234, 82, 42, 42, rng, radius=8, breathe=0.6),
        poly_pts([(244, 72), (244, 82)]), poly_pts([(266, 72), (266, 82)]),
        poly_pts([(244, 124), (244, 134)]), poly_pts([(266, 124), (266, 134)]),
        poly_pts([(224, 94), (234, 94)]), poly_pts([(224, 112), (234, 112)]),
        poly_pts([(276, 94), (286, 94)]), poly_pts([(276, 112), (286, 112)]),
        chaikin_smooth([(244, 104), (252, 112), (267, 95)], 1),
    ]
    svg3 = wrap_svg([
        f'<path d="{w3_cloud}" fill="{WASH_APRICOT}"/>',
        f'<path d="{w3_shield}" fill="{WASH_SAGE}"/>',
        f'<path d="{_ink_d(s3_ink, 20271103, hw=2.05)}" fill="{INK_BLACK}"/>',
    ], 360, 220)
    p3 = LETTER_DIR / "letter-step3-pure-local.svg"
    p3.write_text(svg3, "utf-8")
    outputs["step3"] = str(p3)

    # Vignette 4: Empty state — Relaxed HEYTEA porcelain teacup on saucer beside resting cushioned headphones
    w4_hp1 = path_to_svg_d(polygon_to_path(arc_pts(88, 144, 19, 28, 0, 360, steps=22, rot_deg=-22)[:-1]), precision=1)
    w4_hp2 = path_to_svg_d(polygon_to_path(arc_pts(176, 144, 19, 28, 0, 360, steps=22, rot_deg=22)[:-1]), precision=1)
    w4_cup = path_to_svg_d(make_rough_wash_rect_path(228, 114, 56, 48, rng, radius=14), precision=1)
    s4_ink = [
        # Cushioned headband double-arch + tilted earcups with inner plush rings
        cubic_pts((74, 126), (76, 56), (188, 56), (190, 126)),
        cubic_pts((88, 118), (94, 72), (170, 72), (176, 118)),
        arc_pts(88, 144, 19, 28, 0, 360, steps=26, rot_deg=-22),
        arc_pts(95, 142, 9, 18, -72, 72, steps=14, rot_deg=-22),
        arc_pts(176, 144, 19, 28, 0, 360, steps=26, rot_deg=22),
        arc_pts(169, 142, 9, 18, 108, 252, steps=14, rot_deg=22),
        # Porcelain teacup with oval top rim + handle + saucer + gentle steam curls
        *make_wobbly_box_strokes(226, 112, 56, 48, rng, radius=14, breathe=0.8),
        arc_pts(254, 113, 25, 5, 0, 180, steps=14),
        arc_pts(282, 134, 12, 11, -85, 85, steps=14),
        chaikin_smooth([(212, 162), (254, 168), (298, 162)], 1),
        cubic_pts((244, 96), (238, 80), (252, 72), (246, 54)),
        cubic_pts((264, 96), (258, 80), (272, 72), (266, 54)),
        chaikin_smooth([(38, 176), (180, 174), (322, 177)], 1),
    ]
    svg4 = wrap_svg([
        f'<path d="{w4_hp1}" fill="{WASH_CREAM}"/><path d="{w4_hp2}" fill="{WASH_CREAM}"/>',
        f'<path d="{w4_cup}" fill="{WASH_APRICOT}"/>',
        f'<path d="{_ink_d(s4_ink, 20271104, hw=2.05)}" fill="{INK_BLACK}"/>',
    ], 360, 220)
    p4 = LETTER_DIR / "letter-empty-resting.svg"
    p4.write_text(svg4, "utf-8")
    outputs["empty_resting"] = str(p4)

    # Pure Monochrome Physical Letterpress Seals (Universal Emblem + 10 Localized Languages)
    (LETTER_DIR / "stamp-vermilion.png").unlink(missing_ok=True)
    stamps_dir = LETTER_DIR / "stamps"
    stamps_dir.mkdir(parents=True, exist_ok=True)

    cjk_ttf = FONTS_DIR / "QuietSketch-Regular.ttf"
    lat_ttf = FONTS_DIR / "QuietSketch-Bold.ttf"

    for ink_key in ("black", "white"):
        out_u = LETTER_DIR / f"stamp-{ink_key}.png"
        generate_letterpress_stamp(
            out_png=out_u,
            cjk_font_path=cjk_ttf,
            latin_font_path=lat_ttf,
            top_arc="LOCAL BLUETOOTH · NO CLOUD",
            bottom_arc="INDEPENDENT TOOL · V1.0",
            center_lines=(),
            ink_name=ink_key,
            seed=20270102,
            size=540,
        )
        outputs[f"stamp_universal_{ink_key}"] = str(out_u)

    localized_seals: dict[str, tuple[str, str, tuple[str, str]]] = {
        "en": ("LOCAL BLUETOOTH · NO CLOUD", "INDEPENDENT TOOL · V1.0", ("PURE LOCAL", "FIRMWARE SAFE")),
        "zh-Hans": ("LOCAL BLUETOOTH · NO CLOUD", "INDEPENDENT TOOL · V1.0", ("纯本地直连", "固件原样保留")),
        "zh-Hant": ("LOCAL BLUETOOTH · NO CLOUD", "INDEPENDENT TOOL · V1.0", ("純本地直連", "韌體原樣保留")),
        "ja": ("LOCAL BLUETOOTH · NO CLOUD", "INDEPENDENT TOOL · V1.0", ("完全ローカル", "更新強制なし")),
        "ko": ("LOCAL BLUETOOTH · NO CLOUD", "INDEPENDENT TOOL · V1.0", ("순수 로컬 연결", "펌웨어 보존")),
        "de": ("LOKALES BLUETOOTH · OHNE CLOUD", "UNABHÄNGIGES TOOL · V1.0", ("REIN LOKAL", "OHNE CLOUD")),
        "fr": ("BLUETOOTH LOCAL · SANS CLOUD", "OUTIL INDÉPENDANT · V1.0", ("100% LOCAL", "SANS COMPTE")),
        "es": ("BLUETOOTH LOCAL · SIN NUBE", "HERRAMIENTA LOCAL · V1.0", ("100% LOCAL", "SIN CUENTA")),
        "pl": ("LOKALNY BLUETOOTH · BEZ CHMURY", "NIEZALEŻNE NARZĘDZIE · V1.0", ("100% LOKALNIE", "BEZ CHMURY")),
        "ru": ("ПРЯМОЙ BLUETOOTH · БЕЗ ОБЛАКА", "НЕЗАВИСИМАЯ УТИЛИТА · V1.0", ("БЕЗ ОБЛАКА", "БЕЗ АККАУНТА")),
    }
    for idx, (loc, (t_arc, b_arc, c_lines)) in enumerate(localized_seals.items()):
        out_loc = stamps_dir / f"stamp-{loc}.png"
        generate_letterpress_stamp(
            out_png=out_loc,
            cjk_font_path=cjk_ttf,
            latin_font_path=lat_ttf,
            top_arc=t_arc,
            bottom_arc=b_arc,
            center_lines=c_lines,
            ink_name="black",
            seed=20270120 + idx * 17,
            size=540,
        )
        outputs[f"stamp_{loc}"] = str(out_loc)

    return outputs


def build_all_illustrations() -> dict[str, object]:
    brand_info = export_brand_and_appicons()
    dev_cat, prod_map = build_all_device_illustrations()
    letter_info = build_letter_illustrations_and_stamps()
    return {
        "brand": brand_info,
        "device_silhouettes": len(dev_cat),
        "mapped_bose_products": len(prod_map),
        "letter_and_stamps": letter_info,
    }


if __name__ == "__main__":
    info = build_all_illustrations()
    print(json.dumps(info, ensure_ascii=False, indent=2))
