#!/usr/bin/env python3
"""Hand-drawn UI Component Kit & Mobile/macOS Fast Widget Blueprints for 1.0.

Generates pure-vector `<path>` SVG components (zero external font dependency!) following
the HEYTEA GO white-paper + single black ink stroke + neutral gray hairline aesthetic:

1. In-App Interactive UI Components (`assets/handdrawn/components/`):
   - Toggles (`comp-toggle-off.svg`, `comp-toggle-on.svg`)
   - Volume slider rail (`comp-slider-volume.svg`)
   - Discrete 11-tick ANC rail (`comp-slider-anc.svg`)
   - 3-band & 5-band Equalizer vertical rails + preset pills (`comp-eq-3band.svg`, `comp-eq-5band.svg`)
   - 3-segment & 4-segment selectors (`comp-segmented-3.svg`, `comp-segmented-4.svg`)
   - Mode list row with edit `…` & favorite star (`comp-mode-row.svg`)
   - 2-column HEYTEA function tiles (`comp-tile-grid.svg`)
   - Multipoint dual-device switcher (`comp-multipoint-card.svg`)
   - Bottom half-sheet container (`comp-half-sheet.svg`)
   - Status & battery capsule tags (`comp-badges.svg`)

2. iOS / iPadOS / macOS Unique Fast Component Blueprints (`assets/handdrawn/widgets/`):
   - iOS Home Screen Small Interactive Widget (`widget-ios-small.svg`, 170x170)
   - iOS Home Screen Medium Interactive Widget (`widget-ios-medium.svg`, 364x170)
   - iOS 18/26 Control Center & Lock Screen `ControlWidget` Suite (`widget-ios-controls.svg`, 364x156)
   - macOS Menu Bar Quick Popover (`widget-macos-menubar.svg`, 320x420)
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

from build_fonts import layout_text_paths_svg
from build_icons import build_icon_registry
from stroke_engine import (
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
    dot_path,
    make_rough_fill_capsule_path,
    make_rough_wash_rect_path,
    make_wobbly_box_strokes,
    make_wobbly_capsule_strokes,
    make_wobbly_circle_strokes,
    make_wobbly_line,
    path_to_svg_d,
    poly_pts,
    polygon_to_path,
    strokes_to_merged_path,
    wrap_svg,
)

REPO_ROOT = HERE.parents[1]
ASSETS_DIR = REPO_ROOT / "assets" / "handdrawn"
COMP_DIR = ASSETS_DIR / "components"
WIDGET_DIR = ASSETS_DIR / "widgets"


def _d(strokes: Sequence[Stroke], seed: int, hw: float = 1.6, style: str = "ink", wob: float = 0.8) -> str:
    p = strokes_to_merged_path(strokes, seed=seed, style=style, half_w=hw, wobble_scale=wob)
    return path_to_svg_d(p, rdp_eps=0.08, precision=2)


def _text_el(
    text: str,
    x: float,
    y: float,
    size: float,
    fill: str = INK_BLACK,
    style: str = "ink",
    seed: int = 2027,
    align: str = "left",
    bounce: float = 0.8,
    tilt: float = 1.0,
) -> str:
    ds, _ = layout_text_paths_svg(
        text,
        start_x=x,
        baseline_y=y,
        font_px=size,
        style=style,
        seed_base=seed,
        bounce_px=bounce,
        tilt_deg=tilt,
        align=align,
    )
    return "\n".join(f'<path d="{d}" fill="{fill}"/>' for d in ds if d)


def _icon_el(icon_d: str, x: float, y: float, size: float = 20.0, fill: str = INK_BLACK) -> str:
    sc = size / 24.0
    return f'<g transform="translate({x:.1f},{y:.1f}) scale({sc:.4f})"><path d="{icon_d}" fill="{fill}"/></g>'


def _mini_headphone_el(x: float, y: float, scale: float = 1.0, fill: str = INK_BLACK) -> str:
    strokes = [
        cubic_pts((18, 42), (17, 6), (67, 6), (66, 42)),
        cubic_pts((27, 24), (35, 13), (49, 13), (57, 24)),
        arc_pts(21, 50, 8.5, 14.5, 0, 360, steps=24, rot_deg=-12),
        arc_pts(63, 50, 8.5, 14.5, 0, 360, steps=24, rot_deg=12),
    ]
    wash_l = path_to_svg_d(polygon_to_path(arc_pts(21, 50, 8, 13.5, 0, 360, steps=18, rot_deg=-12)[:-1]), precision=1)
    wash_r = path_to_svg_d(polygon_to_path(arc_pts(63, 50, 8, 13.5, 0, 360, steps=18, rot_deg=12)[:-1]), precision=1)
    d_ink = _d(strokes, seed=202744, hw=1.85)
    return (
        f'<g transform="translate({x:.1f},{y:.1f}) scale({scale:.3f})">'
        f'<path d="{wash_l}" fill="{WASH_CREAM}"/><path d="{wash_r}" fill="{WASH_CREAM}"/>'
        f'<path d="{d_ink}" fill="{fill}"/></g>'
    )


def build_all_components_and_widgets() -> dict[str, list[str]]:
    COMP_DIR.mkdir(parents=True, exist_ok=True)
    WIDGET_DIR.mkdir(parents=True, exist_ok=True)
    rng = random.Random(20273000)

    icon_reg = build_icon_registry()
    icons: dict[str, str] = {}
    for idx, (k, (_, fn)) in enumerate(icon_reg.items()):
        icons[k] = path_to_svg_d(fn(random.Random(20271000 + idx * 131)), rdp_eps=0.04, precision=2)

    built_comp: list[str] = []
    built_widgets: list[str] = []

    def save_comp(name: str, elems: Sequence[str], w: int, h: int, bg: str = PAPER_WHITE) -> None:
        p = COMP_DIR / f"{name}.svg"
        p.write_text(wrap_svg(elems, w, h, bg=bg, bg_radius=14), "utf-8")
        built_comp.append(str(p))

    def save_widget(name: str, elems: Sequence[str], w: int, h: int, bg: str = PAPER_WHITE, r: float = 24.0) -> None:
        p = WIDGET_DIR / f"{name}.svg"
        p.write_text(wrap_svg(elems, w, h, bg=bg, bg_radius=r), "utf-8")
        built_widgets.append(str(p))

    # 1. Toggles (OFF & ON)
    t_off_track = _d(make_wobbly_capsule_strokes(10, 10, 56, 30, rng, breathe=0.9), 3001, hw=1.5)
    t_off_knob = _d(make_wobbly_circle_strokes(25, 25, 10.0, rng), 3002, hw=1.5)
    save_comp("comp-toggle-off", [
        f'<path d="{t_off_track}" fill="{INK_BLACK}"/>',
        f'<path d="{t_off_knob}" fill="{INK_DARK_MUTED}"/>',
    ], 76, 50)

    t_on_fill = path_to_svg_d(make_rough_fill_capsule_path(10, 10, 56, 30, rng, jitter=0.9), precision=1)
    t_on_knob = path_to_svg_d(polygon_to_path(arc_pts(51, 25, 10.5, 10.5, 0, 360, steps=24)[:-1]), precision=1)
    save_comp("comp-toggle-on", [
        f'<path d="{t_on_fill}" fill="{INK_BLACK}"/>',
        f'<path d="{t_on_knob}" fill="{PAPER_WHITE}"/>',
    ], 76, 50)

    # 2. Full-width Volume Slider (`ui.md` §3)
    vol_bg = _d([make_wobbly_line((54, 32), (282, 32), rng, bow=0.9)], 3010, hw=1.6)
    vol_act = _d([make_wobbly_line((54, 32), (168, 32), rng, bow=0.7)], 3011, hw=2.6)
    vol_knob_fill = path_to_svg_d(polygon_to_path(arc_pts(168, 32, 9.5, 9.5, 0, 360, steps=22)[:-1]), precision=1)
    vol_knob_rim = _d(make_wobbly_circle_strokes(168, 32, 9.5, rng), 3012, hw=1.6)
    save_comp("comp-slider-volume", [
        _icon_el(icons["ctrl-volume"], 16, 20, size=24),
        f'<path d="{vol_bg}" fill="{HAIRLINE_GRAY}"/>',
        f'<path d="{vol_act}" fill="{INK_BLACK}"/>',
        f'<path d="{vol_knob_fill}" fill="{PAPER_WHITE}"/>',
        f'<path d="{vol_knob_rim}" fill="{INK_BLACK}"/>',
        _text_el("26", 300, 39, 22, fill=INK_BLACK, seed=3013),
    ], 344, 64)

    # 3. Discrete 11-Tick ANC Rail (`ui.md` §4.1 `消噪 0..10`)
    ticks: list[Stroke] = [make_wobbly_line((28, 56), (316, 56), rng, bow=0.9)]
    for i in range(11):
        tx = 28 + i * (288.0 / 10.0)
        th = 9.0 if i in (0, 5, 10) else 5.5
        ticks.append(poly_pts([(tx, 56 - th), (tx, 56 + th)]))
    anc_rail = _d(ticks, 3020, hw=1.35)
    anc_act = _d([make_wobbly_line((28, 56), (258, 56), rng, bow=0.7)], 3021, hw=2.5)
    anc_knob = path_to_svg_d(polygon_to_path(arc_pts(258, 56, 10.5, 10.5, 0, 360, steps=24)[:-1]), precision=1)
    save_comp("comp-slider-anc", [
        _text_el("消噪", 28, 28, 20, fill=INK_BLACK, seed=3022),
        _text_el("8 / 10", 316, 28, 19, fill=INK_DARK_MUTED, seed=3023, align="right"),
        f'<path d="{anc_rail}" fill="{INK_DARK_MUTED}" fill-opacity="0.55"/>',
        f'<path d="{anc_act}" fill="{INK_BLACK}"/>',
        f'<path d="{anc_knob}" fill="{INK_BLACK}"/>',
        _text_el("低", 28, 88, 15, fill=INK_DARK_MUTED, seed=3024),
        _text_el("中", 172, 88, 15, fill=INK_DARK_MUTED, seed=3025, align="center"),
        _text_el("高", 316, 88, 15, fill=INK_BLACK, seed=3026, align="right"),
    ], 344, 104)

    # 4. 3-Band Equalizer (`ui.md` §4.4 `低音 / 中音 / 高音` + 2x2 Preset Pills)
    eq_elems: list[str] = [
        _text_el("平衡器", 24, 34, 22, fill=INK_BLACK, seed=3030),
        _text_el("重置", 320, 33, 17, fill=INK_DARK_MUTED, seed=3031, align="right"),
    ]
    # Zero dB dotted center horizon
    zero_line = _d([make_wobbly_line((42, 128), (302, 128), rng, bow=0.6)], 3032, hw=1.0)
    eq_elems.append(f'<path d="{zero_line}" fill="{HAIRLINE_GRAY}"/>')
    bands_3 = [("低音", "+3", 96, 86), ("中音", "0", 128, 172), ("高音", "+2", 106, 258)]
    for b_idx, (blabel, bval, ky, bx) in enumerate(bands_3):
        eq_elems.append(_text_el(bval, bx, 64, 19, fill=INK_BLACK, seed=3040 + b_idx * 7, align="center"))
        rail_d = _d([make_wobbly_line((bx, 78), (bx, 178), rng, bow=0.7)], 3050 + b_idx, hw=1.5)
        act_d = _d([make_wobbly_line((bx, 128), (bx, ky), rng, bow=0.5)], 3060 + b_idx, hw=2.6)
        kf = path_to_svg_d(polygon_to_path(arc_pts(bx, ky, 9.0, 9.0, 0, 360, steps=20)[:-1]), precision=1)
        kr = _d(make_wobbly_circle_strokes(bx, ky, 9.0, rng), 3070 + b_idx, hw=1.5)
        eq_elems.extend([
            f'<path d="{rail_d}" fill="{HAIRLINE_GRAY}"/>',
            f'<path d="{act_d}" fill="{INK_BLACK}"/>',
            f'<path d="{kf}" fill="{PAPER_WHITE}"/>',
            f'<path d="{kr}" fill="{INK_BLACK}"/>',
            _text_el(blabel, bx, 202, 17, fill=INK_DARK_MUTED, seed=3080 + b_idx * 7, align="center"),
        ])
    presets = [("低音增强", 24, 220, True), ("低音减弱", 178, 220, False), ("高音增强", 24, 266, False), ("高音减弱", 178, 266, False)]
    for p_idx, (pname, px, py, active) in enumerate(presets):
        if active:
            pf = path_to_svg_d(make_rough_fill_capsule_path(px, py, 142, 36, rng), precision=1)
            eq_elems.append(f'<path d="{pf}" fill="{INK_BLACK}"/>')
            eq_elems.append(_text_el(pname, px + 71, py + 24, 16, fill=PAPER_WHITE, seed=3090 + p_idx * 11, align="center"))
        else:
            pr = _d(make_wobbly_capsule_strokes(px, py, 142, 36, rng, breathe=0.8), 3100 + p_idx, hw=1.3)
            eq_elems.append(f'<path d="{pr}" fill="{INK_BLACK}"/>')
            eq_elems.append(_text_el(pname, px + 71, py + 24, 16, fill=INK_BLACK, seed=3090 + p_idx * 11, align="center"))
    save_comp("comp-eq-3band", eq_elems, 344, 318)

    # 5. 5-Band Equalizer (`低音 / 低中 / 中音 / 高中 / 高音`)
    eq5_elems: list[str] = [
        _text_el("五段均衡", 24, 34, 21, fill=INK_BLACK, seed=3110),
        _text_el("重置", 320, 33, 16, fill=INK_DARK_MUTED, seed=3112, align="right"),
        f'<path d="{_d([make_wobbly_line((32, 126), (312, 126), rng, bow=0.6)], 3111, hw=1.0)}" fill="{HAIRLINE_GRAY}"/>',
    ]
    bands_5 = [("低", "+3", 94, 52), ("低中", "+1", 112, 112), ("中", "0", 126, 172), ("高中", "+2", 104, 232), ("高", "+4", 86, 292)]
    for b_idx, (blabel, bval, ky, bx) in enumerate(bands_5):
        eq5_elems.append(_text_el(bval, bx, 64, 16, fill=INK_BLACK, seed=3115 + b_idx * 5, align="center"))
        rail_d = _d([make_wobbly_line((bx, 76), (bx, 176), rng, bow=0.6)], 3120 + b_idx, hw=1.4)
        act_d = _d([make_wobbly_line((bx, 126), (bx, ky), rng, bow=0.4)], 3125 + b_idx, hw=2.4)
        kf = path_to_svg_d(polygon_to_path(arc_pts(bx, ky, 8.0, 8.0, 0, 360, steps=18)[:-1]), precision=1)
        kr = _d(make_wobbly_circle_strokes(bx, ky, 8.0, rng), 3135 + b_idx, hw=1.45)
        eq5_elems.extend([
            f'<path d="{rail_d}" fill="{HAIRLINE_GRAY}"/>',
            f'<path d="{act_d}" fill="{INK_BLACK}"/>',
            f'<path d="{kf}" fill="{PAPER_WHITE}"/>',
            f'<path d="{kr}" fill="{INK_BLACK}"/>',
            _text_el(blabel, bx, 200, 15, fill=INK_DARK_MUTED, seed=3130 + b_idx * 9, align="center"),
        ])
    save_comp("comp-eq-5band", eq5_elems, 344, 218)

    # 6. 3-Segment Selector (`沉浸式音频`: `关闭 / 静态 / 动态`)
    seg3_outer = _d(make_wobbly_capsule_strokes(16, 14, 312, 44, rng, breathe=0.9), 3140, hw=1.4)
    seg3_act = path_to_svg_d(make_rough_fill_capsule_path(122, 18, 100, 36, rng), precision=1)
    save_comp("comp-segmented-3", [
        f'<path d="{seg3_outer}" fill="{INK_BLACK}"/>',
        f'<path d="{seg3_act}" fill="{INK_BLACK}"/>',
        _text_el("关闭", 68, 42, 17, fill=INK_DARK_MUTED, seed=3141, align="center"),
        _text_el("静态", 172, 42, 17, fill=PAPER_WHITE, seed=3142, align="center"),
        _text_el("动态", 276, 42, 17, fill=INK_DARK_MUTED, seed=3143, align="center"),
    ], 344, 72)

    # 7. 4-Segment Selector (`自助语音`: `高 / 中 / 低 / 关闭`)
    seg4_outer = _d(make_wobbly_capsule_strokes(16, 14, 312, 44, rng, breathe=0.9), 3150, hw=1.4)
    seg4_act = path_to_svg_d(make_rough_fill_capsule_path(96, 18, 74, 36, rng), precision=1)
    save_comp("comp-segmented-4", [
        f'<path d="{seg4_outer}" fill="{INK_BLACK}"/>',
        f'<path d="{seg4_act}" fill="{INK_BLACK}"/>',
        _text_el("高", 55, 42, 17, fill=INK_DARK_MUTED, seed=3151, align="center"),
        _text_el("中", 133, 42, 17, fill=PAPER_WHITE, seed=3152, align="center"),
        _text_el("低", 211, 42, 17, fill=INK_DARK_MUTED, seed=3153, align="center"),
        _text_el("关闭", 288, 42, 17, fill=INK_DARK_MUTED, seed=3154, align="center"),
    ], 344, 72)

    # 8. Mode List Row (`ui.md` §4.2: left icon + name + `…` edit + star favorite)
    mrow_wash = path_to_svg_d(make_rough_wash_rect_path(14, 12, 316, 56, rng, radius=14), precision=1)
    mrow_box = _d(make_wobbly_box_strokes(12, 10, 320, 60, rng, radius=14, breathe=1.0), 3160, hw=1.5)
    save_comp("comp-mode-row", [
        f'<path d="{mrow_wash}" fill="{WASH_CREAM}"/>',
        f'<path d="{mrow_box}" fill="{INK_BLACK}"/>',
        _icon_el(icons["mode-commute"], 28, 28, size=24),
        _text_el("通勤", 64, 47, 20, fill=INK_BLACK, seed=3161),
        _icon_el(icons["nav-more"], 256, 29, size=22, fill=INK_DARK_MUTED),
        _icon_el(icons["status-star-filled"], 292, 29, size=22, fill=INK_BLACK),
    ], 344, 80)

    # 9. 2-Column HEYTEA Function Tiles (`模式` / `音频源`)
    t1_wash = path_to_svg_d(make_rough_wash_rect_path(16, 14, 150, 64, rng, radius=14), precision=1)
    t1_box = _d(make_wobbly_box_strokes(14, 12, 152, 66, rng, radius=14, breathe=1.0), 3170, hw=1.45)
    t2_box = _d(make_wobbly_box_strokes(178, 12, 152, 66, rng, radius=14, breathe=1.0), 3171, hw=1.45)
    save_comp("comp-tile-grid", [
        f'<path d="{t1_wash}" fill="{WASH_CREAM}"/>',
        f'<path d="{t1_box}" fill="{INK_BLACK}"/>',
        _icon_el(icons["mode-quiet"], 28, 33, size=24),
        _text_el("模式", 62, 52, 19, fill=INK_BLACK, seed=3172),
        f'<path d="{t2_box}" fill="{INK_BLACK}"/>',
        _icon_el(icons["ctrl-multipoint"], 192, 33, size=24),
        _text_el("音频源", 226, 52, 19, fill=INK_BLACK, seed=3173),
    ], 344, 90)

    # 10. Multipoint Dual-Device Card (`蓝牙多点连接`: MacBook Pro + iPhone)
    mp_box = _d(make_wobbly_box_strokes(12, 12, 320, 124, rng, radius=16, breathe=1.1), 3180, hw=1.45)
    mp_div = _d([make_wobbly_line((28, 74), (316, 74), rng, bow=0.6)], 3181, hw=0.95)
    mp_tag = path_to_svg_d(make_rough_fill_capsule_path(246, 30, 68, 26, rng), precision=1)
    save_comp("comp-multipoint-card", [
        f'<path d="{mp_box}" fill="{INK_BLACK}"/>',
        _icon_el(icons["ctrl-multipoint"], 26, 30, size=22),
        _text_el("MacBook", 58, 50, 19, fill=INK_BLACK, seed=3182),
        f'<path d="{mp_tag}" fill="{INK_BLACK}"/>',
        _text_el("已连接", 280, 48, 14, fill=PAPER_WHITE, seed=3183, align="center"),
        f'<path d="{mp_div}" fill="{HAIRLINE_GRAY}"/>',
        _icon_el(icons["status-bt"], 26, 92, size=22, fill=INK_DARK_MUTED),
        _text_el("iPhone", 58, 111, 19, fill=INK_BLACK, seed=3184),
        _text_el("流来自", 280, 110, 15, fill=INK_DARK_MUTED, seed=3185, align="center"),
    ], 344, 148)

    # 11. Bottom Half-Sheet Container (`ui.md` §1 & §4 — populated with real controls)
    hs_top_l = arc_pts(34, 38, 24, 24, 180, 270, steps=10)
    hs_top_r = arc_pts(310, 38, 24, 24, 270, 360, steps=10)
    hs_arch = _d([
        poly_pts([(10, 246), (10, 38)]) + hs_top_l[1:] + poly_pts([(34, 14), (310, 14)])[1:] + hs_top_r[1:] + poly_pts([(334, 38), (334, 246)])[1:],
    ], 3190, hw=1.65)
    hs_grab = _d([make_wobbly_line((150, 28), (194, 28), rng, bow=0.5)], 3191, hw=2.4)
    hs_div1 = _d([make_wobbly_line((28, 76), (316, 76), rng, bow=0.5)], 3194, hw=0.9)
    hs_div2 = _d([make_wobbly_line((28, 178), (316, 178), rng, bow=0.5)], 3195, hw=0.9)
    hs_ticks: list[Stroke] = [make_wobbly_line((32, 144), (312, 144), rng, bow=0.7)]
    for i in range(11):
        tx = 32 + i * (280.0 / 10.0)
        th = 6.5 if i in (0, 5, 10) else 4.0
        hs_ticks.append(poly_pts([(tx, 144 - th), (tx, 144 + th)]))
    hs_rail = _d(hs_ticks, 3196, hw=1.2)
    hs_act = _d([make_wobbly_line((32, 144), (256, 144), rng, bow=0.5)], 3197, hw=2.3)
    hs_knob_f = path_to_svg_d(polygon_to_path(arc_pts(256, 144, 8.5, 8.5, 0, 360, steps=20)[:-1]), precision=1)
    hs_knob_r = _d(make_wobbly_circle_strokes(256, 144, 8.5, rng), 3198, hw=1.45)
    hs_tog_on = path_to_svg_d(make_rough_fill_capsule_path(272, 192, 44, 24, rng, jitter=0.7), precision=1)
    hs_tog_k = path_to_svg_d(polygon_to_path(arc_pts(304, 204, 8.0, 8.0, 0, 360, steps=18)[:-1]), precision=1)
    save_comp("comp-half-sheet", [
        f'<path d="{hs_arch}" fill="{INK_BLACK}"/>',
        f'<path d="{hs_grab}" fill="{INK_DARK_MUTED}"/>',
        _icon_el(icons["nav-close"], 22, 40, size=21),
        _text_el("噪音控制", 172, 58, 21, fill=INK_BLACK, seed=3192, align="center"),
        f'<path d="{hs_div1}" fill="{HAIRLINE_GRAY}"/>',
        _text_el("消噪级别", 30, 110, 17, fill=INK_BLACK, seed=3193),
        _text_el("8 / 10", 314, 110, 16, fill=INK_DARK_MUTED, seed=3199, align="right"),
        f'<path d="{hs_rail}" fill="{INK_DARK_MUTED}" fill-opacity="0.5"/>',
        f'<path d="{hs_act}" fill="{INK_BLACK}"/>',
        f'<path d="{hs_knob_f}" fill="{PAPER_WHITE}"/>',
        f'<path d="{hs_knob_r}" fill="{INK_BLACK}"/>',
        f'<path d="{hs_div2}" fill="{HAIRLINE_GRAY}"/>',
        _icon_el(icons["ctrl-wind"], 28, 193, size=20),
        _text_el("防风噪", 56, 210, 17, fill=INK_BLACK, seed=3208),
        f'<path d="{hs_tog_on}" fill="{INK_BLACK}"/>',
        f'<path d="{hs_tog_k}" fill="{PAPER_WHITE}"/>',
    ], 344, 250)

    # 12. Hand-Drawn Status & Battery Capsules (`已连接` / `90%` / `L 95% · R 95%` / `纯本地直连`)
    b1_w = path_to_svg_d(make_rough_fill_capsule_path(14, 14, 96, 34, rng), precision=1)
    b2_r = _d(make_wobbly_capsule_strokes(122, 14, 92, 34, rng, breathe=0.8), 3200, hw=1.3)
    b3_w = path_to_svg_d(make_rough_fill_capsule_path(226, 14, 104, 34, rng), precision=1)
    b3_r = _d(make_wobbly_capsule_strokes(226, 14, 104, 34, rng, breathe=0.8), 3201, hw=1.3)
    save_comp("comp-badges", [
        f'<path d="{b1_w}" fill="{INK_BLACK}"/>',
        _text_el("已连接", 62, 37, 15, fill=PAPER_WHITE, seed=3202, align="center"),
        f'<path d="{b2_r}" fill="{INK_BLACK}"/>',
        _icon_el(icons["status-battery-full"], 134, 21, size=20),
        _text_el("90%", 182, 37, 16, fill=INK_BLACK, seed=3203, align="center"),
        f'<path d="{b3_w}" fill="{WASH_SAGE}"/>',
        f'<path d="{b3_r}" fill="{INK_BLACK}"/>',
        _text_el("纯本地直连", 278, 37, 14, fill=INK_BLACK, seed=3204, align="center"),
    ], 344, 62)

    # -----------------------------------------------------------------------
    # Unique Mobile (iOS Home Widget + Control Center) & macOS Popover Blueprints
    # -----------------------------------------------------------------------

    # Widget 1: iOS Small Interactive Home Widget (170x170)
    ws_border = _d(make_wobbly_box_strokes(6, 6, 158, 158, rng, radius=24, breathe=0.9), 4001, hw=1.3)
    ws_pill_act = path_to_svg_d(make_rough_fill_capsule_path(16, 118, 66, 34, rng), precision=1)
    ws_pill_2 = _d(make_wobbly_capsule_strokes(88, 118, 66, 34, rng, breathe=0.7), 4002, hw=1.2)
    save_widget("widget-ios-small", [
        f'<path d="{ws_border}" fill="{HAIRLINE_GRAY}"/>',
        _mini_headphone_el(12, 12, scale=0.82),
        _text_el("90%", 150, 42, 24, fill=INK_BLACK, seed=4003, align="right"),
        _text_el("QC Ultra 2", 18, 98, 17, fill=INK_BLACK, seed=4004),
        f'<path d="{ws_pill_act}" fill="{INK_BLACK}"/>',
        _text_el("安静", 49, 141, 15, fill=PAPER_WHITE, seed=4005, align="center"),
        f'<path d="{ws_pill_2}" fill="{INK_BLACK}"/>',
        _text_el("通透", 121, 141, 15, fill=INK_BLACK, seed=4006, align="center"),
    ], 170, 170, r=28)

    # Widget 2: iOS Medium Interactive Home Widget (364x170 — 1-tap Modes + Multipoint)
    wm_border = _d(make_wobbly_box_strokes(6, 6, 352, 158, rng, radius=24, breathe=1.0), 4010, hw=1.3)
    wm_m1 = path_to_svg_d(make_rough_fill_capsule_path(18, 114, 102, 38, rng), precision=1)
    wm_m2 = _d(make_wobbly_capsule_strokes(131, 114, 102, 38, rng, breathe=0.8), 4011, hw=1.25)
    wm_m3 = _d(make_wobbly_capsule_strokes(244, 114, 102, 38, rng, breathe=0.8), 4012, hw=1.25)
    wm_mp = path_to_svg_d(make_rough_fill_capsule_path(236, 22, 110, 28, rng), precision=1)
    save_widget("widget-ios-medium", [
        f'<path d="{wm_border}" fill="{HAIRLINE_GRAY}"/>',
        _mini_headphone_el(16, 16, scale=1.05),
        _text_el("QC Ultra 2", 112, 46, 22, fill=INK_BLACK, seed=4013),
        _icon_el(icons["status-battery-full"], 112, 60, size=20),
        _text_el("90% · 消噪 10", 138, 76, 16, fill=INK_DARK_MUTED, seed=4014),
        f'<path d="{wm_mp}" fill="{WASH_CREAM}"/>',
        _text_el("Mac + iPhone", 291, 41, 13, fill=INK_BLACK, seed=4015, align="center"),
        f'<path d="{wm_m1}" fill="{INK_BLACK}"/>',
        _icon_el(icons["mode-quiet"], 28, 123, size=19, fill=PAPER_WHITE),
        _text_el("安静", 78, 139, 16, fill=PAPER_WHITE, seed=4016, align="center"),
        f'<path d="{wm_m2}" fill="{INK_BLACK}"/>',
        _icon_el(icons["mode-aware"], 141, 123, size=19, fill=INK_BLACK),
        _text_el("通透", 191, 139, 16, fill=INK_BLACK, seed=4017, align="center"),
        f'<path d="{wm_m3}" fill="{INK_BLACK}"/>',
        _icon_el(icons["mode-immersion"], 254, 123, size=19, fill=INK_BLACK),
        _text_el("沉浸", 304, 139, 16, fill=INK_BLACK, seed=4018, align="center"),
    ], 364, 170, r=28)

    # Widget 3: iOS 18/26 Control Center & Lock Screen `ControlWidget` Suite (364x148)
    cc_1 = path_to_svg_d(polygon_to_path(arc_pts(54, 66, 34, 34, 0, 360, steps=28)[:-1]), precision=1)
    cc_2 = _d(make_wobbly_capsule_strokes(108, 32, 148, 68, rng, breathe=0.9), 4020, hw=1.45)
    cc_3 = _d(make_wobbly_circle_strokes(310, 66, 34, rng), 4021, hw=1.45)
    save_widget("widget-ios-controls", [
        f'<path d="{cc_1}" fill="{INK_BLACK}"/>',
        _icon_el(icons["ctrl-anc"], 41, 53, size=26, fill=PAPER_WHITE),
        _text_el("消噪开关", 54, 126, 14, fill=INK_DARK_MUTED, seed=4022, align="center"),
        f'<path d="{cc_2}" fill="{INK_BLACK}"/>',
        _icon_el(icons["mode-aware"], 124, 53, size=26, fill=INK_BLACK),
        _text_el("感知外界", 202, 72, 17, fill=INK_BLACK, seed=4023, align="center"),
        _text_el("控制中心胶囊", 182, 126, 14, fill=INK_DARK_MUTED, seed=4024, align="center"),
        f'<path d="{cc_3}" fill="{INK_BLACK}"/>',
        _icon_el(icons["ctrl-find-chirp"], 297, 53, size=26, fill=INK_BLACK),
        _text_el("鸣叫查找", 310, 126, 14, fill=INK_DARK_MUTED, seed=4025, align="center"),
    ], 364, 148, r=24)

    # Widget 4: macOS Menu Bar Quick Popover (320x390)
    pop_frame = _d(make_wobbly_box_strokes(8, 18, 304, 362, rng, radius=20, breathe=1.0), 4030, hw=1.5)
    pop_caret = _d([chaikin_smooth([(148, 18), (160, 6), (172, 18)], 1)], 4031, hw=1.5)
    pop_div1 = _d([make_wobbly_line((24, 102), (296, 102), rng, bow=0.6)], 4032, hw=0.95)
    pop_div2 = _d([make_wobbly_line((24, 176), (296, 176), rng, bow=0.6)], 4033, hw=0.95)
    pop_div3 = _d([make_wobbly_line((24, 268), (296, 268), rng, bow=0.6)], 4034, hw=0.95)
    pm1 = path_to_svg_d(make_rough_fill_capsule_path(24, 118, 84, 38, rng), precision=1)
    pm2 = _d(make_wobbly_capsule_strokes(118, 118, 84, 38, rng, breathe=0.8), 4035, hw=1.25)
    pm3 = _d(make_wobbly_capsule_strokes(212, 118, 84, 38, rng, breathe=0.8), 4036, hw=1.25)
    p_anc_rail = _d([make_wobbly_line((28, 232), (292, 232), rng, bow=0.7)], 4037, hw=1.4)
    p_anc_act = _d([make_wobbly_line((28, 232), (242, 232), rng, bow=0.6)], 4038, hw=2.5)
    p_anc_k = path_to_svg_d(polygon_to_path(arc_pts(242, 232, 8.5, 8.5, 0, 360, steps=20)[:-1]), precision=1)
    save_widget("widget-macos-menubar", [
        f'<path d="{pop_caret}" fill="{INK_BLACK}"/>',
        f'<path d="{pop_frame}" fill="{INK_BLACK}"/>',
        _mini_headphone_el(20, 26, scale=0.95),
        _text_el("QC Ultra 2", 108, 56, 20, fill=INK_BLACK, seed=4040),
        _text_el("90% · 已连接", 108, 82, 15, fill=INK_DARK_MUTED, seed=4041),
        _icon_el(icons["nav-settings"], 274, 38, size=20, fill=INK_DARK_MUTED),
        f'<path d="{pop_div1}" fill="{HAIRLINE_GRAY}"/>',
        f'<path d="{pm1}" fill="{INK_BLACK}"/>',
        _text_el("安静", 66, 143, 16, fill=PAPER_WHITE, seed=4042, align="center"),
        f'<path d="{pm2}" fill="{INK_BLACK}"/>',
        _text_el("通透", 160, 143, 16, fill=INK_BLACK, seed=4043, align="center"),
        f'<path d="{pm3}" fill="{INK_BLACK}"/>',
        _text_el("沉浸", 254, 143, 16, fill=INK_BLACK, seed=4044, align="center"),
        f'<path d="{pop_div2}" fill="{HAIRLINE_GRAY}"/>',
        _text_el("消噪级别", 26, 206, 16, fill=INK_BLACK, seed=4045),
        _text_el("8", 292, 206, 17, fill=INK_BLACK, seed=4046, align="right"),
        f'<path d="{p_anc_rail}" fill="{HAIRLINE_GRAY}"/>',
        f'<path d="{p_anc_act}" fill="{INK_BLACK}"/>',
        f'<path d="{p_anc_k}" fill="{INK_BLACK}"/>',
        f'<path d="{pop_div3}" fill="{HAIRLINE_GRAY}"/>',
        _text_el("多点音频源", 26, 298, 16, fill=INK_BLACK, seed=4047),
        _icon_el(icons["action-check"], 26, 318, size=18),
        _text_el("MacBook Pro", 52, 333, 16, fill=INK_BLACK, seed=4048),
        _icon_el(icons["action-check"], 26, 346, size=18),
        _text_el("iPhone", 52, 361, 16, fill=INK_DARK_MUTED, seed=4049),
    ], 320, 390, r=20)

    # 13. Language Switcher Sheet Card (`nav-language` + 10 native language pills in pure B&W)
    lp_box = _d(make_wobbly_box_strokes(10, 10, 324, 156, rng, radius=16, breathe=1.0), 3300, hw=1.45)
    lp_elems: list[str] = [
        f'<path d="{lp_box}" fill="{INK_BLACK}"/>',
        _icon_el(icons["nav-language"], 24, 22, size=22),
        _text_el("Language · 语言 · 言語", 54, 41, 17, fill=INK_BLACK, seed=3301),
    ]
    langs_grid = [
        ("English", 24, 58, True), ("简体中文", 124, 58, False), ("繁體中文", 224, 58, False),
        ("日本語", 24, 96, False), ("한국어", 124, 96, False), ("Deutsch", 224, 96, False),
        ("Polski", 24, 130, False), ("Français", 124, 130, False), ("Русский", 224, 130, False),
    ]
    for l_idx, (lname, lx, ly, is_act) in enumerate(langs_grid):
        if is_act:
            lf = path_to_svg_d(make_rough_fill_capsule_path(lx, ly, 92, 28, rng), precision=1)
            lp_elems.append(f'<path d="{lf}" fill="{INK_BLACK}"/>')
            lp_elems.append(_text_el(lname, lx + 46, ly + 20, 13, fill=PAPER_WHITE, seed=3310 + l_idx, align="center"))
        else:
            lr = _d(make_wobbly_capsule_strokes(lx, ly, 92, 28, rng, breathe=0.6), 3320 + l_idx, hw=1.15)
            lp_elems.append(f'<path d="{lr}" fill="{INK_BLACK}"/>')
            lp_elems.append(_text_el(lname, lx + 46, ly + 20, 13, fill=INK_BLACK, seed=3310 + l_idx, align="center"))
    save_comp("comp-language-picker", lp_elems, 344, 176)

    # 14. Elastic Multilingual Pills Stress Card (2-char CJK vs Polish/Russian/Japanese/Korean vs 21-char German!)
    el_elems: list[str] = []
    pill_rows = [
        [("消噪", 68, True), ("外音取り込み", 126, False), ("주변음 허용", 112, False)],
        [("Geräuschunterdrückung", 206, True), ("Cisza", 76, False)],
        [("Redukcja hałasu", 150, False), ("Шумоподавление", 154, False)],
    ]
    for r_i, row_items in enumerate(pill_rows):
        cx_p = 14
        cy_p = 12 + r_i * 44
        for c_i, (plbl, pw, act) in enumerate(row_items):
            if act:
                pf = path_to_svg_d(make_rough_fill_capsule_path(cx_p, cy_p, pw, 34, rng), precision=1)
                el_elems.append(f'<path d="{pf}" fill="{INK_BLACK}"/>')
                el_elems.append(_text_el(plbl, cx_p + pw * 0.5, cy_p + 23, 14, fill=PAPER_WHITE, seed=3400 + r_i * 10 + c_i, align="center"))
            else:
                pr = _d(make_wobbly_capsule_strokes(cx_p, cy_p, pw, 34, rng, breathe=0.7), 3420 + r_i * 10 + c_i, hw=1.25)
                el_elems.append(f'<path d="{pr}" fill="{INK_BLACK}"/>')
                el_elems.append(_text_el(plbl, cx_p + pw * 0.5, cy_p + 23, 14, fill=INK_BLACK, seed=3400 + r_i * 10 + c_i, align="center"))
            cx_p += pw + 10
    save_comp("comp-multilang-elastic-pills", el_elems, 344, 146)

    # 15. Pure Iconographic Media Transport & Audio Sources Bar (Zero text needed — works in every language!)
    tr_box = _d(make_wobbly_box_strokes(10, 10, 324, 58, rng, radius=16, breathe=0.9), 3450, hw=1.4)
    tr_play_fill = path_to_svg_d(polygon_to_path(arc_pts(98, 39, 18, 18, 0, 360, steps=24)[:-1]), precision=1)
    tr_div = _d([make_wobbly_line((176, 20), (176, 58), rng, bow=0.5)], 3451, hw=1.0)
    save_comp("comp-playback-and-sources", [
        f'<path d="{tr_box}" fill="{INK_BLACK}"/>',
        _icon_el(icons["media-prev"], 34, 28, size=22),
        f'<path d="{tr_play_fill}" fill="{INK_BLACK}"/>',
        _icon_el(icons["media-play"], 88, 28, size=21, fill=PAPER_WHITE),
        _icon_el(icons["media-next"], 134, 28, size=22),
        f'<path d="{tr_div}" fill="{HAIRLINE_GRAY}"/>',
        _icon_el(icons["ctrl-source-bt"], 192, 28, size=21, fill=INK_BLACK),
        _icon_el(icons["ctrl-source-le-audio"], 228, 28, size=21, fill=INK_DARK_MUTED),
        _icon_el(icons["ctrl-source-usb"], 264, 28, size=21, fill=INK_DARK_MUTED),
        _icon_el(icons["ctrl-source-aux"], 298, 28, size=21, fill=INK_DARK_MUTED),
    ], 344, 78)

    # Widget 5 & 6: Localized iOS Medium Widgets (English & Deutsch/Japanese stress proof!)
    def _build_localized_medium_widget(
        slug: str,
        status_str: str,
        mp_str: str,
        m1_str: str,
        m2_str: str,
        m3_str: str,
        seed_base: int,
    ) -> None:
        b_d = _d(make_wobbly_box_strokes(6, 6, 352, 158, rng, radius=24, breathe=1.0), seed_base, hw=1.3)
        c1 = path_to_svg_d(make_rough_fill_capsule_path(18, 114, 102, 38, rng), precision=1)
        c2 = _d(make_wobbly_capsule_strokes(131, 114, 102, 38, rng, breathe=0.8), seed_base + 1, hw=1.25)
        c3 = _d(make_wobbly_capsule_strokes(244, 114, 102, 38, rng, breathe=0.8), seed_base + 2, hw=1.25)
        mp = path_to_svg_d(make_rough_fill_capsule_path(228, 22, 118, 28, rng), precision=1)
        f_sz_m = 13 if max(len(m1_str), len(m2_str), len(m3_str)) >= 8 else 15
        save_widget(slug, [
            f'<path d="{b_d}" fill="{HAIRLINE_GRAY}"/>',
            _mini_headphone_el(16, 16, scale=1.05),
            _text_el("QC Ultra 2", 112, 46, 21, fill=INK_BLACK, seed=seed_base + 3),
            _icon_el(icons["status-battery-full"], 112, 60, size=20),
            _text_el(status_str, 138, 76, 15, fill=INK_DARK_MUTED, seed=seed_base + 4),
            f'<path d="{mp}" fill="{WASH_CREAM}"/>',
            _text_el(mp_str, 287, 41, 12, fill=INK_BLACK, seed=seed_base + 5, align="center"),
            f'<path d="{c1}" fill="{INK_BLACK}"/>',
            _icon_el(icons["mode-quiet"], 24, 124, size=17, fill=PAPER_WHITE),
            _text_el(m1_str, 76, 139, f_sz_m, fill=PAPER_WHITE, seed=seed_base + 6, align="center"),
            f'<path d="{c2}" fill="{INK_BLACK}"/>',
            _icon_el(icons["mode-aware"], 137, 124, size=17, fill=INK_BLACK),
            _text_el(m2_str, 189, 139, f_sz_m, fill=INK_BLACK, seed=seed_base + 7, align="center"),
            f'<path d="{c3}" fill="{INK_BLACK}"/>',
            _icon_el(icons["mode-immersion"], 250, 124, size=17, fill=INK_BLACK),
            _text_el(m3_str, 302, 139, f_sz_m, fill=INK_BLACK, seed=seed_base + 8, align="center"),
        ], 364, 170, r=28)

    _build_localized_medium_widget("widget-ios-medium-en", "90% · ANC 10", "Mac + iPhone", "Quiet", "Aware", "Immersion", 4100)
    _build_localized_medium_widget("widget-ios-medium-ja", "90% · 消音 10", "2台同時接続", "静寂", "外音取込", "空間音響", 4120)
    _build_localized_medium_widget("widget-ios-medium-de", "90% · ANC 10", "Mehrpunkt", "Leise", "Umgebung", "Immersion", 4140)

    return {"components": built_comp, "widgets": built_widgets}


if __name__ == "__main__":
    res = build_all_components_and_widgets()
    print(json.dumps({"components": len(res["components"]), "widgets": len(res["widgets"])}, indent=2))
