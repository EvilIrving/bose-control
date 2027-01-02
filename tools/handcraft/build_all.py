#!/usr/bin/env python3
"""Master Pure Monochrome Multilingual Hand-Drawn Asset Forge & 5-Sheet Visual Verifier."""

from __future__ import annotations

import json
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
if str(HERE) not in sys.path:
    sys.path.insert(0, str(HERE))

from fontTools.ttLib import TTFont
from PIL import Image, ImageDraw, ImageFont

from build_components import build_all_components_and_widgets
from build_exports import export_swift_kit, export_web_kit
from build_font_microscope import build_font_microscope_sheets
from build_fonts import build_all_fonts
from build_icons import build_all_icons
from build_illustrations import build_all_illustrations
from multilingual_vocab import LOCALIZED_SHOWCASE
from stroke_engine import render_svg_to_png

REPO_ROOT = HERE.parents[1]
ASSETS_DIR = REPO_ROOT / "assets" / "handdrawn"
SPECIMEN_DIR = ASSETS_DIR / "specimens"


def _paste_svg(canvas: Image.Image, svg_path: Path, x: int, y: int, w: int, h: int) -> None:
    tmp = SPECIMEN_DIR / f"_tmp_{svg_path.stem}_{w}x{h}.png"
    render_svg_to_png(svg_path.read_text("utf-8"), tmp, w, h)
    im = Image.open(tmp).convert("RGBA")
    canvas.alpha_composite(im, (x, y))
    tmp.unlink(missing_ok=True)


def render_all_specimens() -> list[str]:
    SPECIMEN_DIR.mkdir(parents=True, exist_ok=True)
    # Remove old v1-v3 4-sheet filenames if different
    for old_png in SPECIMEN_DIR.glob("*.png"):
        old_png.unlink(missing_ok=True)

    fonts_dir = ASSETS_DIR / "fonts"
    cjk_ink_ttf = fonts_dir / "QuietSketchCJKInk-Subset.ttf"
    cjk_pen_ttf = fonts_dir / "QuietSketchCJKPencil-Subset.ttf"
    lat_ink_ttf = fonts_dir / "QuietSketchInk-Regular.ttf"
    lat_pen_ttf = fonts_dir / "QuietSketchPencil-Regular.ttf"

    cjk_cmap = TTFont(str(cjk_ink_ttf)).getBestCmap() or {}
    lat_cmap = TTFont(str(lat_ink_ttf)).getBestCmap() or {}

    def assert_covered(txt: str) -> None:
        missing = [ch for ch in txt if ord(ch) > 0x20 and ord(ch) not in cjk_cmap]
        if missing:
            raise RuntimeError(f"Tofu guard failed! Missing glyphs {missing} in string: {txt}")

    f_hdr = ImageFont.truetype(str(lat_ink_ttf), 20)
    f_cjk_lg = ImageFont.truetype(str(cjk_ink_ttf), 34)
    f_cjk_md = ImageFont.truetype(str(cjk_ink_ttf), 24)
    f_cjk_sm = ImageFont.truetype(str(cjk_ink_ttf), 18)
    f_pen_md = ImageFont.truetype(str(cjk_pen_ttf), 25)
    f_lat_md = ImageFont.truetype(str(lat_ink_ttf), 28)

    # Pure Monochrome Black & White + Neutral Gray Palette
    INK = (17, 17, 17, 255)
    MUTED = (118, 118, 118, 255)
    RULE = (230, 230, 230, 255)
    WHITE = (255, 255, 255, 255)
    SURFACE = (246, 246, 246, 255)

    def fit_txt(dr: ImageDraw.ImageDraw, xy: tuple[int, int], txt: str, max_w: int, fill: tuple[int, int, int, int], base_size: int) -> None:
        assert_covered(txt)
        sz = base_size
        f = ImageFont.truetype(str(cjk_ink_ttf), sz)
        while sz > 13 and (dr.textbbox((0, 0), txt, font=f)[2] - dr.textbbox((0, 0), txt, font=f)[0]) > max_w:
            sz -= 1
            f = ImageFont.truetype(str(cjk_ink_ttf), sz)
        dr.text(xy, txt, fill=fill, font=f)

    def draw_txt(dr: ImageDraw.ImageDraw, xy: tuple[int, int], txt: str, fill: tuple[int, int, int, int], font: ImageFont.FreeTypeFont) -> None:
        assert_covered(txt)
        dr.text(xy, txt, fill=fill, font=font)

    sheets: list[str] = []

    # ================ SHEET 1: 19-Language Global Font Specimen (1680x1480) ================
    s1 = Image.new("RGBA", (1680, 1480), WHITE)
    d1 = ImageDraw.Draw(s1)
    draw_txt(
        d1,
        (64, 36),
        f"01 / GLOBAL MULTILINGUAL HAND-DRAWN FONTS  (ALPHABETIC {len(lat_cmap)} + GLOBAL CJK/KANA/HANGUL {len(cjk_cmap)} GLYPHS · PURE B&W)",
        MUTED,
        f_hdr,
    )
    d1.line((64, 72, 1616, 72), fill=RULE, width=2)

    draw_txt(d1, (64, 90), "Currencies & Symbols:  $0.99   €1,99   £0.99   ¥100   ₩1,100   9,99 zł   ₽99   ₺29   ₹89   ₴39   25.000₫   32 Ω   ±3 dB   90%", INK, f_lat_md)
    d1.line((64, 136, 1616, 136), fill=RULE, width=1)

    locales_list = list(LOCALIZED_SHOWCASE.items())
    for idx, (loc_code, bundle) in enumerate(locales_list):
        col = idx % 2
        row = idx // 2
        bx = 64 + col * 788
        by = 154 + row * 124
        d1.rounded_rectangle((bx, by, bx + 764, by + 112), radius=14, fill=SURFACE, outline=RULE, width=1)
        head = f"[{loc_code}]  {bundle['lang_name']}  ·  {bundle['letter_title']}"
        modes = f"{bundle['quiet']}  /  {bundle['aware']}  /  {bundle['immersion']}  ·  {bundle['anc']}  ·  {bundle['multipoint']}"
        fit_txt(d1, (bx + 18, by + 14), head, 728, INK, 24)
        fit_txt(d1, (bx + 18, by + 50), modes, 728, INK, 18)
        fit_txt(d1, (bx + 18, by + 80), bundle["tagline"], 728, MUTED, 18)

    p1 = SPECIMEN_DIR / "01-specimen-multilingual-fonts.png"
    s1.save(p1)
    sheets.append(str(p1))

    # ================ SHEET 2: Pure B&W Brand Logos, AppIcons & 8 Hardware Silhouettes (1600x1280) ================
    s2 = Image.new("RGBA", (1600, 1280), WHITE)
    d2 = ImageDraw.Draw(s2)
    draw_txt(d2, (72, 42), "02 / PURE MONOCHROME BRAND LOGOS, iOS/macOS APPICONS & 8 HARDWARE SILHOUETTES (108 MODELS)", MUTED, f_hdr)
    d2.line((72, 80, 1528, 80), fill=RULE, width=2)

    brand_dir = ASSETS_DIR / "brand"
    icon_cards = [
        (brand_dir / "ios-AppIcon.appiconset" / "AppIcon.png", "iOS Light 1024", True),
        (brand_dir / "ios-AppIcon.appiconset" / "AppIcon-Dark.png", "iOS 18 Dark", False),
        (brand_dir / "ios-AppIcon.appiconset" / "AppIcon-Tinted.png", "iOS 18 Tinted", False),
        (brand_dir / "macos-AppIcon.appiconset" / "icon_512.png", "macOS Squircle", False),
    ]
    for idx, (img_p, label, add_border) in enumerate(icon_cards):
        cx = 72 + idx * 236
        im = Image.open(img_p).convert("RGBA").resize((192, 192), Image.Resampling.LANCZOS)
        if idx < 3:
            mask = Image.new("L", (192, 192), 0)
            ImageDraw.Draw(mask).rounded_rectangle((0, 0, 191, 191), radius=43, fill=255)
            s2.paste(im, (cx, 108), mask)
            if add_border:
                d2.rounded_rectangle((cx, 108, cx + 191, 300), radius=43, outline=RULE, width=2)
        else:
            s2.alpha_composite(im, (cx, 108))
        draw_txt(d2, (cx + 22, 314), label, INK, f_hdr)

    _paste_svg(s2, brand_dir / "logo-headphone-mark.svg", 1036, 114, 180, 180)
    draw_txt(d2, (1054, 314), "Headphone Mark", INK, f_hdr)
    _paste_svg(s2, brand_dir / "logo-earcup-seal.svg", 1280, 114, 180, 180)
    draw_txt(d2, (1312, 314), "Editorial Seal", INK, f_hdr)

    d2.rounded_rectangle((1036, 356, 1500, 398), radius=10, fill=SURFACE, outline=RULE, width=2)
    mb36 = Image.open(brand_dir / "MenuBarTemplate@2x.png").convert("RGBA")
    mb18 = Image.open(brand_dir / "MenuBarTemplate.png").convert("RGBA")
    s2.alpha_composite(mb36, (1056, 359))
    s2.alpha_composite(mb18, (1108, 368))
    draw_txt(d2, (1144, 365), "macOS MenuBar @2x(36px) & @1x(18px)", MUTED, f_hdr)

    d2.line((72, 422, 1528, 422), fill=RULE, width=2)
    draw_txt(d2, (72, 442), "8 PURE B&W HARDWARE FORM FACTORS  (MAPPED TO ALL 108 ENTRIES IN internal/bmap/products_13_4_2.json)", MUTED, f_hdr)

    dev_order = [
        ("over-ear-classic", "经典头戴 QC35 / QC45 / QC"),
        ("over-ear-ultra", "旗舰头戴 QC Ultra / Ultra 2"),
        ("over-ear-700", "一体钢弓 NC 700"),
        ("earbuds-in-ear", "降噪耳塞与充电盒 QC / Ultra"),
        ("earbuds-open-clip", "开放式耳夹 Ultra Open 1 / 2"),
        ("audio-frames", "音频太阳镜 Bose Frames"),
        ("neckband", "颈挂耳机 QC30 / SoundWear"),
        ("portable-speaker", "便携与家用音箱 SoundLink"),
    ]
    for idx, (slug, title) in enumerate(dev_order):
        col = idx % 4
        row = idx // 4
        bx = 72 + col * 372
        by = 486 + row * 380
        d2.rounded_rectangle((bx, by, bx + 344, by + 344), radius=20, fill=SURFACE, outline=RULE, width=2)
        _paste_svg(s2, ASSETS_DIR / "devices" / f"{slug}.svg", bx + 12, by + 24, 320, 240)
        draw_txt(d2, (bx + 22, by + 278), title, INK, f_cjk_sm)
        draw_txt(d2, (bx + 22, by + 308), slug, MUTED, f_hdr)

    p2 = SPECIMEN_DIR / "02-specimen-brand-and-devices.png"
    s2.save(p2)
    sheets.append(str(p2))

    # ================ SHEET 3: All 101 Language-Neutral UI Micro-Icons (1680x1600) ================
    s3 = Image.new("RGBA", (1680, 1600), WHITE)
    d3 = ImageDraw.Draw(s3)
    icons_manifest = json.loads((ASSETS_DIR / "icons" / "icons-manifest.json").read_text("utf-8"))
    draw_txt(
        d3,
        (56, 36),
        f"03 / {len(icons_manifest)} LANGUAGE-NEUTRAL PURE B&W UI MICRO-ICONS  (ALL 37 AUDIO MODES + 22 SHORTCUTS + SOURCES + TRANSPORT)",
        MUTED,
        f_hdr,
    )
    d3.line((56, 72, 1624, 72), fill=RULE, width=2)

    cols = 9
    for idx, icon_id in enumerate(icons_manifest.keys()):
        col = idx % cols
        row = idx // cols
        cx = 56 + col * 175
        cy = 96 + row * 122
        d3.rounded_rectangle((cx, cy, cx + 163, cy + 108), radius=12, fill=SURFACE, outline=RULE, width=1)
        svg_p = ASSETS_DIR / "icons" / f"{icon_id}.svg"
        _paste_svg(s3, svg_p, cx + 18, cy + 16, 38, 38)
        _paste_svg(s3, svg_p, cx + 74, cy + 26, 20, 20)
        short_lbl = icon_id.split("-", 1)[1] if "-" in icon_id else icon_id
        fit_txt(d3, (cx + 10, cy + 72), short_lbl, 144, INK, 18)

    p3 = SPECIMEN_DIR / "03-specimen-99-icons.png"
    s3.save(p3)
    sheets.append(str(p3))

    # ================ SHEET 4: Pure B&W Elastic UI Components & iOS/macOS Fast Widgets (1600x1420) ================
    s4 = Image.new("RGBA", (1600, 1420), SURFACE)
    d4 = ImageDraw.Draw(s4)
    draw_txt(d4, (64, 36), "04 / PURE B&W ELASTIC MULTILINGUAL UI COMPONENTS & iOS / macOS FAST WIDGETS", MUTED, f_hdr)
    d4.line((64, 72, 1536, 72), fill=RULE, width=2)

    comp_dir = ASSETS_DIR / "components"
    wid_dir = ASSETS_DIR / "widgets"

    # Column 1: Core Controls
    _paste_svg(s4, comp_dir / "comp-badges.svg", 64, 98, 344, 62)
    _paste_svg(s4, comp_dir / "comp-toggle-off.svg", 64, 174, 76, 50)
    _paste_svg(s4, comp_dir / "comp-toggle-on.svg", 156, 174, 76, 50)
    _paste_svg(s4, comp_dir / "comp-slider-volume.svg", 64, 238, 344, 64)
    _paste_svg(s4, comp_dir / "comp-slider-anc.svg", 64, 316, 344, 104)
    _paste_svg(s4, comp_dir / "comp-segmented-3.svg", 64, 434, 344, 72)
    _paste_svg(s4, comp_dir / "comp-tile-grid.svg", 64, 520, 344, 90)
    _paste_svg(s4, comp_dir / "comp-mode-row.svg", 64, 624, 344, 80)
    _paste_svg(s4, comp_dir / "comp-multipoint-card.svg", 64, 718, 344, 148)
    _paste_svg(s4, comp_dir / "comp-eq-3band.svg", 64, 880, 344, 318)
    _paste_svg(s4, comp_dir / "comp-playback-and-sources.svg", 64, 1214, 344, 78)

    # Column 2: Multilingual Elastic Pills, Language Picker, 5-Band EQ, Half-Sheet & German Widget
    _paste_svg(s4, comp_dir / "comp-language-picker.svg", 456, 98, 344, 176)
    _paste_svg(s4, comp_dir / "comp-multilang-elastic-pills.svg", 456, 290, 344, 146)
    _paste_svg(s4, comp_dir / "comp-eq-5band.svg", 456, 452, 344, 218)
    _paste_svg(s4, comp_dir / "comp-segmented-4.svg", 456, 684, 344, 72)
    _paste_svg(s4, comp_dir / "comp-half-sheet.svg", 456, 770, 344, 250)
    _paste_svg(s4, wid_dir / "widget-ios-medium-de.svg", 456, 1034, 364, 170)
    _paste_svg(s4, wid_dir / "widget-ios-medium-ja.svg", 456, 1218, 364, 170)

    # Column 3: iOS Home Widgets (ZH / EN), Control Center & macOS Menu Bar Popover
    _paste_svg(s4, wid_dir / "widget-ios-small.svg", 856, 98, 170, 170)
    _paste_svg(s4, wid_dir / "widget-ios-medium.svg", 856, 286, 364, 170)
    _paste_svg(s4, wid_dir / "widget-ios-controls.svg", 856, 474, 364, 148)
    _paste_svg(s4, wid_dir / "widget-macos-menubar.svg", 856, 642, 320, 390)
    _paste_svg(s4, wid_dir / "widget-ios-medium-en.svg", 856, 1052, 364, 170)

    p4 = SPECIMEN_DIR / "04-specimen-components-and-widgets.png"
    s4.save(p4)
    sheets.append(str(p4))

    # ================ SHEET 5: Pure B&W User Letter Sketches & 10-Locale Monochrome Letterpress Seals (1600x1260) ================
    s5 = Image.new("RGBA", (1600, 1260), WHITE)
    d5 = ImageDraw.Draw(s5)
    draw_txt(d5, (64, 36), "05 / PURE B&W ONBOARDING LETTER SKETCHES & MULTILINGUAL MONOCHROME LETTERPRESS SEALS", MUTED, f_hdr)
    d5.line((64, 72, 1536, 72), fill=RULE, width=2)

    let_dir = ASSETS_DIR / "letter"
    sketches = [
        ("letter-step1-bluetooth.svg", "Step 1 · System Bluetooth"),
        ("letter-step2-direct-tune.svg", "Step 2 · Direct BLE Control"),
        ("letter-step3-pure-local.svg", "Step 3 · No Cloud / Firmware Safe"),
        ("letter-empty-resting.svg", "Empty · Tea & Quiet Headphones"),
    ]
    for idx, (fn, cap) in enumerate(sketches):
        bx = 64 + idx * 374
        d5.rounded_rectangle((bx, 98, bx + 350, 356), radius=18, fill=SURFACE, outline=RULE, width=2)
        _paste_svg(s5, let_dir / fn, bx + 5, 104, 340, 208)
        draw_txt(d5, (bx + 18, 320), cap, INK, f_hdr)

    d5.line((64, 388, 1536, 388), fill=RULE, width=2)
    draw_txt(d5, (64, 408), "UNIVERSAL EMBLEM SEAL (LIGHT & DARK) + 10 LOCALIZED MONOCHROME BLACK-INK SEALS (ZERO RED/COLOR)", MUTED, f_hdr)

    seal_items = [
        (let_dir / "stamp-black.png", "Universal (Light)", False),
        (let_dir / "stamp-white.png", "Universal (Dark)", True),
        (let_dir / "stamps" / "stamp-en.png", "English (en)", False),
        (let_dir / "stamps" / "stamp-zh-Hans.png", "简体中文 (zh-Hans)", False),
        (let_dir / "stamps" / "stamp-zh-Hant.png", "繁體中文 (zh-Hant)", False),
        (let_dir / "stamps" / "stamp-ja.png", "日本語 (ja)", False),
        (let_dir / "stamps" / "stamp-ko.png", "한국어 (ko)", False),
        (let_dir / "stamps" / "stamp-de.png", "Deutsch (de)", False),
        (let_dir / "stamps" / "stamp-fr.png", "Français (fr)", False),
        (let_dir / "stamps" / "stamp-es.png", "Español (es)", False),
        (let_dir / "stamps" / "stamp-pl.png", "Polski (pl)", False),
        (let_dir / "stamps" / "stamp-ru.png", "Русский (ru)", False),
    ]
    for idx, (sp, lbl, is_dark) in enumerate(seal_items):
        col = idx % 6
        row = idx // 6
        bx = 64 + col * 248
        by = 452 + row * 384
        bg_col = (18, 18, 18, 255) if is_dark else SURFACE
        txt_col = WHITE if is_dark else INK
        d5.rounded_rectangle((bx, by, bx + 232, by + 356), radius=18, fill=bg_col, outline=RULE, width=1)
        im = Image.open(sp).convert("RGBA").resize((196, 196), Image.Resampling.LANCZOS)
        s5.alpha_composite(im, (bx + 18, by + 24))
        draw_txt(d5, (bx + 18, by + 316), lbl, txt_col, f_cjk_sm)

    p5 = SPECIMEN_DIR / "05-specimen-letter-and-multilang-stamps.png"
    s5.save(p5)
    sheets.append(str(p5))

    sheets.extend(build_font_microscope_sheets())
    return sheets


def main() -> None:
    fonts_rep = build_all_fonts()
    icons_rep = build_all_icons()
    illust_rep = build_all_illustrations()
    comp_rep = build_all_components_and_widgets()
    web_rep = export_web_kit()
    swift_rep = export_swift_kit()
    sheets = render_all_specimens()

    summary = {
        "fonts": fonts_rep,
        "icons_count": len(icons_rep),
        "illustrations": illust_rep,
        "components_count": len(comp_rep["components"]),
        "widgets_count": len(comp_rep["widgets"]),
        "web_kit": web_rep,
        "swift_kit": swift_rep,
        "specimens": sheets,
    }
    print(json.dumps(summary, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
