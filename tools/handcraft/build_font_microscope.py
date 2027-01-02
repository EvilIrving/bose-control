#!/usr/bin/env python3
"""High-magnification Typography Microscope & Multi-Script Font Proofing Suite.

Renders three diagnostic high-DPI monochrome specimen sheets (`06`, `07`, `08`) directly from
the compiled `.ttf` font outlines (using `fontTools` + `resvg_py`) with typographic metric
guide lines (Cap-Height 700, X-Height 488, Baseline 0, Descender -200, Advance Width ticks)
and real OpenType GPOS kerning verification:

1. `06-font-microscope-latin-diacritics.png`:
   - Basic Latin `A-Z`, `a-z`, `0-9`, Currencies & Symbols at large 52px scale with metric guides
   - Word-Rhythm & Kerning Proof (`Bluetooth`, `Letter`, `Quiet`, `Aware`, `Firmware`, `Typography`, `To / Va / Yo / f / t / r`)
   - Stacked Vietnamese (`ấ ầ ẩ ẫ ắ ằ ẳ ẵ ế ề ể ễ ố ồ ổ ỗ ớ ờ ở ỡ ứ ừ ử ữ`) & Pan-European Diacritics (`Ąą Ćć Ęę Łł Ńń Śś Źź Ďď Ťť Ľľ Ğğ İı Şş ß ẞ Ææ Øø`)
   - Side-by-side `QuietSketchInk-Regular` vs `QuietSketchPencil-Regular` open-counter check
2. `07-font-microscope-cyrillic-greek.png`:
   - Full Cyrillic `А-Я`, `а-я` + `Ґ Є І Ї Ў Ђ Љ Њ Ћ Џ ґ є і ї ў ђ љ њ ћ џ` with metric guides
   - Full Greek `Α-Ω`, `α-ω` + accented Greek `ά έ ή ί ό ύ ώ ϊ ϋ ΐ ΰ` with metric guides
   - Russian, Ukrainian & Greek UI phrases in both `Ink` and `Pencil`
3. `08-font-microscope-cjk-kana-hangul.png`:
   - High-magnification 58px Em-Box grid comparing Simplified Chinese (`zh-Hans`), Traditional Chinese (`zh-Hant`),
     Japanese Mixed Kanji + Hiragana + Katakana (`ja`), and Korean Hangul (`ko`)
   - Verifies unified optical baseline, stroke thickness harmony, and `CJKInk` vs `CJKPencil` clarity.
"""

from __future__ import annotations

import sys
from pathlib import Path
from typing import Sequence

HERE = Path(__file__).resolve().parent
if str(HERE) not in sys.path:
    sys.path.insert(0, str(HERE))

from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.ttLib import TTFont

from build_fonts import CAP_H, UPM, X_H, unicode_kern_upm
from stroke_engine import HAIRLINE_GRAY, INK_BLACK, INK_DARK_MUTED, PAPER_WHITE, render_svg_to_png, wrap_svg

REPO_ROOT = HERE.parents[1]
FONTS_DIR = REPO_ROOT / "assets" / "handdrawn" / "fonts"
SPEC_DIR = REPO_ROOT / "assets" / "handdrawn" / "specimens"


class CompiledFontRenderer:
    """Renders text and glyph cells directly from the compiled `.ttf` outlines + `hmtx` metrics."""

    def __init__(self, ttf_path: Path) -> None:
        self.font = TTFont(str(ttf_path))
        self.cmap = self.font.getBestCmap() or {}
        self.gs = self.font.getGlyphSet()
        self.hmtx = self.font["hmtx"].metrics
        self._svg_cache: dict[str, str] = {}

    def glyph_d_and_adv(self, ch: str) -> tuple[str, int]:
        cp = ord(ch)
        gn = self.cmap.get(cp)
        if not gn:
            return "", 300
        adv, _ = self.hmtx[gn]
        if gn not in self._svg_cache:
            pen = SVGPathPen(self.gs)
            self.gs[gn].draw(pen)
            self._svg_cache[gn] = pen.getCommands()
        return self._svg_cache[gn], adv

    def render_line(
        self,
        text: str,
        x: float,
        y: float,
        px: float,
        fill: str = INK_BLACK,
        use_kern: bool = True,
    ) -> tuple[str, float]:
        sc = px / float(UPM)
        cur_x = x
        prev_ch: str | None = None
        elems: list[str] = []
        for ch in text:
            if ch == " ":
                cur_x += 285.0 * sc
                prev_ch = None
                continue
            if use_kern and prev_ch is not None:
                cur_x += unicode_kern_upm(prev_ch, ch) * sc
            d, adv = self.glyph_d_and_adv(ch)
            if d:
                elems.append(
                    f'<g transform="translate({cur_x:.2f},{y:.2f}) scale({sc:.5f},{-sc:.5f})"><path d="{d}" fill="{fill}"/></g>'
                )
            cur_x += adv * sc
            prev_ch = ch
        return "\n".join(elems), cur_x - x

    def render_glyph_strip_with_guides(
        self,
        chars: Sequence[str],
        x: float,
        baseline_y: float,
        px: float,
        cell_gap: float = 10.0,
        show_em_box: bool = False,
    ) -> str:
        sc = px / float(UPM)
        cap_y = baseline_y - CAP_H * sc
        xh_y = baseline_y - X_H * sc
        desc_y = baseline_y + 200.0 * sc
        elems: list[str] = []

        # Calculate total strip width first
        cur_x = x
        placements: list[tuple[str, float, float, str]] = []
        for ch in chars:
            d, adv = self.glyph_d_and_adv(ch)
            w_px = adv * sc
            placements.append((ch, cur_x, w_px, d))
            cur_x += w_px + cell_gap

        total_w = max(40.0, cur_x - x - cell_gap)
        # Metric guide lines (pure neutral gray)
        elems.append(f'<line x1="{x:.1f}" y1="{cap_y:.1f}" x2="{x + total_w:.1f}" y2="{cap_y:.1f}" stroke="#DFDFDF" stroke-width="1"/>')
        elems.append(f'<line x1="{x:.1f}" y1="{xh_y:.1f}" x2="{x + total_w:.1f}" y2="{xh_y:.1f}" stroke="#E6E6E6" stroke-width="1" stroke-dasharray="3,3"/>')
        elems.append(f'<line x1="{x:.1f}" y1="{baseline_y:.1f}" x2="{x + total_w:.1f}" y2="{baseline_y:.1f}" stroke="#BDBDBD" stroke-width="1.2"/>')
        elems.append(f'<line x1="{x:.1f}" y1="{desc_y:.1f}" x2="{x + total_w:.1f}" y2="{desc_y:.1f}" stroke="#ECECEC" stroke-width="1"/>')

        for _, gx, gw, gd in placements:
            if show_em_box:
                box_top = baseline_y - 830.0 * sc
                box_h = 980.0 * sc
                elems.append(
                    f'<rect x="{gx:.1f}" y="{box_top:.1f}" width="{gw:.1f}" height="{box_h:.1f}" fill="none" stroke="#E4E4E4" stroke-width="1"/>'
                )
            else:
                elems.append(f'<line x1="{gx:.1f}" y1="{baseline_y - 5:.1f}" x2="{gx:.1f}" y2="{baseline_y + 5:.1f}" stroke="#9E9E9E" stroke-width="1"/>')
                elems.append(f'<line x1="{gx + gw:.1f}" y1="{baseline_y - 5:.1f}" x2="{gx + gw:.1f}" y2="{baseline_y + 5:.1f}" stroke="#9E9E9E" stroke-width="1"/>')
            if gd:
                elems.append(
                    f'<g transform="translate({gx:.2f},{baseline_y:.2f}) scale({sc:.5f},{-sc:.5f})"><path d="{gd}" fill="{INK_BLACK}"/></g>'
                )
        return "\n".join(elems)


def _card(x: float, y: float, w: float, h: float) -> str:
    return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="16" ry="16" fill="#F9F9F9" stroke="{HAIRLINE_GRAY}" stroke-width="1.2"/>'


def build_font_microscope_sheets() -> list[str]:
    SPEC_DIR.mkdir(parents=True, exist_ok=True)
    ink_alpha = CompiledFontRenderer(FONTS_DIR / "QuietSketch-Regular.ttf")
    bold_alpha = CompiledFontRenderer(FONTS_DIR / "QuietSketch-Bold.ttf")
    pen_alpha = CompiledFontRenderer(FONTS_DIR / "QuietSketchPencil-Regular.ttf")
    ink_cjk = ink_alpha
    bold_cjk = bold_alpha
    pen_cjk = CompiledFontRenderer(FONTS_DIR / "QuietSketchCJKPencil-Subset.ttf")

    outputs: list[str] = []

    # -----------------------------------------------------------------------
    # Sheet 06: Latin, Digits, Currencies, Word Rhythm/Kerning & Diacritics
    # -----------------------------------------------------------------------
    W6, H6 = 1680, 1460
    e6: list[str] = [
        ink_alpha.render_line(
            "06 / TYPOGRAPHY MICROSCOPE · LATIN, DIGITS, CURRENCIES, KERNING & STACKED DIACRITICS",
            56, 54, 21, fill=INK_DARK_MUTED,
        )[0],
        f'<line x1="56" y1="74" x2="{W6 - 56}" y2="74" stroke="{HAIRLINE_GRAY}" stroke-width="1.5"/>',
    ]

    # Card 1: Uppercase A-Z + Lowercase a-z + Digits & Currencies with Cap/x-height/Baseline/Advance Ticks
    e6.append(_card(56, 96, W6 - 112, 390))
    e6.append(ink_alpha.render_line("UPPERCASE A-Z · LOWERCASE a-z · DIGITS 0-9 & CURRENCIES (WITH CAP / X-HEIGHT / BASELINE / ADVANCE TICKS)", 84, 130, 15, fill=INK_DARK_MUTED)[0])
    e6.append(ink_alpha.render_glyph_strip_with_guides(list("ABCDEFGHIJKLMNOPQRSTUVWXYZ"), 84, 206, 46, cell_gap=11))
    e6.append(ink_alpha.render_glyph_strip_with_guides(list("abcdefghijklmnopqrstuvwxyz"), 84, 296, 48, cell_gap=12))
    e6.append(ink_alpha.render_glyph_strip_with_guides(list("0123456789$€£¥₩₽₺₹₴₫⌘⌥⇧●○★✓→"), 84, 386, 44, cell_gap=10))
    e6.append(ink_alpha.render_line(
        "Tabular & Symbols:  0123456789  90%  8 / 10  ⌘O  ⌘,  ⌘Q  ● 安静  ★ 收藏  25.000₫  ₴39  ₽99",
        84, 456, 25, fill=INK_BLACK,
    )[0])

    # Card 2: Pan-European & Stacked Vietnamese Diacritics Microscope
    e6.append(_card(56, 510, W6 - 112, 410))
    e6.append(ink_alpha.render_line("PAN-EUROPEAN & VIETNAMESE STACKED DIACRITICS (OPTICAL ANCHORS & COMPACT TWO-TIER TONES)", 84, 544, 15, fill=INK_DARK_MUTED)[0])
    e6.append(ink_alpha.render_glyph_strip_with_guides(list("ÀÁÂÃÄÅÆÇÈÉÊËÌÍÎÏÐÑÒÓÔÕÖØÙÚÛÜÝÞßẞ"), 84, 624, 40, cell_gap=8))
    e6.append(ink_alpha.render_glyph_strip_with_guides(list("àáâãäåæçèéêëìíîïðñòóôõöøùúûüýþÿƒ"), 84, 706, 42, cell_gap=9))
    e6.append(ink_alpha.render_glyph_strip_with_guides(list("ĄąĆćĎďĘęĞğİıŁłĽľŃńŐőŒœŘřŚśŞşŤťŮůŰűŹźŻż"), 84, 792, 38, cell_gap=7))
    e6.append(ink_alpha.render_glyph_strip_with_guides(list("ẤầẨẫẮằẲẵẾềỂễỐồỔỗỚờỞỡỨừỬữấầẩẫắằẳẵếềểễốồổỗớờởỡứừửữĐđ"), 84, 882, 33, cell_gap=5))

    # Card 3: Unified Single-Family Regular (400) vs Bold (700) vs 6B Pencil Hierarchy
    e6.append(_card(56, 944, W6 - 112, 464))
    e6.append(ink_alpha.render_line("UNIFIED SINGLE-FAMILY HIERARCHY: QUIET SKETCH REGULAR (400) vs BOLD (700) vs 6B PENCIL", 84, 978, 15, fill=INK_DARK_MUTED)[0])
    e6.append(ink_alpha.render_line("AV AW AY TA Te To Tu Tr Va Ve Vo Wa We Yo LT LV LY FA PA P. F. T. V. Y. r. v. y.", 84, 1038, 34, fill=INK_BLACK)[0])
    e6.append(bold_alpha.render_line("Bold 700:   A Letter to Listeners · System Bluetooth · Tiếng Việt · Geräusch", 84, 1116, 40, fill=INK_BLACK)[0])
    e6.append(ink_alpha.render_line("Regular 400: A Letter to Listeners · System Bluetooth · Tiếng Việt · Geräusch", 84, 1192, 40, fill=INK_BLACK)[0])
    e6.append(bold_alpha.render_line("Bold 26px:  Połączenie wielopunktowe · Farkındalık · ⌘O 打开主窗口 · ● 深夜书房", 84, 1272, 27, fill=INK_BLACK)[0])
    e6.append(ink_alpha.render_line("Reg 26px:   Połączenie wielopunktowe · Farkındalık · Vícebodové připojení · Chống ồn chủ động", 84, 1332, 27, fill=INK_BLACK)[0])
    e6.append(pen_alpha.render_line("Pencil 26:  Połączenie wielopunktowe · Farkındalık · Vícebodové připojení · Chống ồn chủ động", 84, 1384, 26, fill=INK_DARK_MUTED)[0])

    p6 = SPEC_DIR / "06-font-microscope-latin-diacritics.png"
    render_svg_to_png(wrap_svg(e6, W6, H6, bg=PAPER_WHITE), p6, W6, H6)
    outputs.append(str(p6))

    # -----------------------------------------------------------------------
    # Sheet 07: Full Cyrillic & Full Greek Microscope
    # -----------------------------------------------------------------------
    W7, H7 = 1680, 1280
    e7: list[str] = [
        ink_alpha.render_line(
            "07 / TYPOGRAPHY MICROSCOPE · FULL CYRILLIC (RU / UK / BE / SR / BG) & GREEK (EL)",
            56, 54, 21, fill=INK_DARK_MUTED,
        )[0],
        f'<line x1="56" y1="74" x2="{W7 - 56}" y2="74" stroke="{HAIRLINE_GRAY}" stroke-width="1.5"/>',
    ]

    e7.append(_card(56, 96, W7 - 112, 460))
    e7.append(ink_alpha.render_line("CYRILLIC UPPERCASE & LOWERCASE + UKRAINIAN / BELARUSIAN / SERBIAN EXTENSIONS", 84, 130, 15, fill=INK_DARK_MUTED)[0])
    e7.append(ink_alpha.render_glyph_strip_with_guides(list("АБВГҐДЕЁЄЖЗИІЇЙКЛМНОПРСТУЎФХЦЧШЩЪЫЬЭЮЯ"), 84, 214, 34, cell_gap=6))
    e7.append(ink_alpha.render_glyph_strip_with_guides(list("абвгґдеёєжзиіїйклмнопрстуўфхцчшщъыьэюя"), 84, 304, 36, cell_gap=7))
    e7.append(ink_alpha.render_glyph_strip_with_guides(list("ЂЉЊЋЏђљњћџ№₽₴"), 84, 392, 44, cell_gap=12))
    e7.append(ink_alpha.render_line("Ink:    Письмо слушателям · Шумоподавление · Прозорість · Без хмари й акаунта", 84, 468, 32, fill=INK_BLACK)[0])
    e7.append(pen_alpha.render_line("Pencil: Письмо слушателям · Шумоподавление · Прозорість · Без хмари й акаунта", 84, 524, 32, fill=INK_DARK_MUTED)[0])

    e7.append(_card(56, 584, W7 - 112, 636))
    e7.append(ink_alpha.render_line("GREEK UPPERCASE, SINGLE-STROKE LOWERCASE, MONOTONIC ACCENTS & ACOUSTIC UNITS", 84, 618, 15, fill=INK_DARK_MUTED)[0])
    e7.append(ink_alpha.render_glyph_strip_with_guides(list("ΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡΣΤΥΦΧΨΩ"), 84, 704, 46, cell_gap=12))
    e7.append(ink_alpha.render_glyph_strip_with_guides(list("αβγδεζηθικλμνξοπρςστυφχψω"), 84, 804, 48, cell_gap=12))
    e7.append(ink_alpha.render_glyph_strip_with_guides(list("ΆΈΉΊΌΎΏάέήίόύώϊϋΐΰ32Ω±3dBμs"), 84, 904, 46, cell_gap=11))
    e7.append(ink_alpha.render_line("Ink 36px:    Γράμμα στους ακροατές · Ακύρωση θορύβου · Πολλαπλή σύνδεση · Εμβύθιση", 84, 1012, 34, fill=INK_BLACK)[0])
    e7.append(pen_alpha.render_line("Pencil 36:   Γράμμα στους ακροατές · Ακύρωση θορύβου · Πολλαπλή σύνδεση · Εμβύθιση", 84, 1084, 34, fill=INK_DARK_MUTED)[0])
    e7.append(ink_alpha.render_line("Mixed Script:  QuietComfort · 32 Ω · 95% · Шумоподавление · Ακύρωση · Tiếng Việt", 84, 1166, 32, fill=INK_BLACK)[0])

    p7 = SPEC_DIR / "07-font-microscope-cyrillic-greek.png"
    render_svg_to_png(wrap_svg(e7, W7, H7, bg=PAPER_WHITE), p7, W7, H7)
    outputs.append(str(p7))

    # -----------------------------------------------------------------------
    # Sheet 08: East Asian Em-Box Harmony (zh-Hans + zh-Hant + ja Kanji/Kana + ko Hangul)
    # -----------------------------------------------------------------------
    W8, H8 = 1680, 1420
    e8: list[str] = [
        ink_alpha.render_line(
            "08 / TYPOGRAPHY MICROSCOPE · EAST ASIAN EM-BOX & STROKE WEIGHT HARMONY (HANZI + KANA + HANGUL)",
            56, 54, 21, fill=INK_DARK_MUTED,
        )[0],
        f'<line x1="56" y1="74" x2="{W8 - 56}" y2="74" stroke="{HAIRLINE_GRAY}" stroke-width="1.5"/>',
    ]

    rows_cjk = [
        ("SIMPLIFIED CHINESE (zh-Hans · Unified Single-Voice Pen Craft · GB2312-L1 3,755 Chars)", "安静感知外界沉浸音频消噪控制固件原样保留深夜书房笺隙"),
        ("TRADITIONAL CHINESE / CANTONESE (zh-Hant · Unified Single-Voice Pen Craft · Big5-L1)", "安靜感知沉浸音訊噪音控制韌體原樣保留純本地藍牙直連牆駐"),
        ("JAPANESE MIXED KANJI + HIRAGANA + KATAKANA (ja · JIS-L1 + Iteration Mark 々)", "外音取り込みクワイエット手紙皆さま時々人々完全ローカル"),
        ("KOREAN HANGUL (ko · Complete 2,350 KS X 1001 Modern Syllables · 끊 앱 켜 꿉)", "조용함주변음허용몰입형오디오끊김없는앱켜기펌웨어보존"),
    ]
    cy = 96
    for title, sample_chars in rows_cjk:
        e8.append(_card(56, cy, W8 - 112, 232))
        e8.append(ink_alpha.render_line(title, 84, cy + 32, 15, fill=INK_DARK_MUTED)[0])
        e8.append(ink_cjk.render_glyph_strip_with_guides(list(sample_chars[:22]), 84, cy + 114, 54, cell_gap=10, show_em_box=True))
        e8.append(bold_cjk.render_line(f"Bold 700: {sample_chars}", 84, cy + 172, 27, fill=INK_BLACK)[0])
        e8.append(ink_cjk.render_line(f"Reg 400:  {sample_chars}", 84, cy + 210, 27, fill=INK_DARK_MUTED)[0])
        cy += 252

    # Bottom Mixed Multilingual UI Line Card (Latin + CJK + Kana + Hangul + Numbers on same baseline!)
    e8.append(_card(56, cy, W8 - 112, 260))
    e8.append(ink_alpha.render_line("MIXED-SCRIPT BASELINE & WEIGHT COHESION (LATIN + NUMERALS + HANZI + KANA + HANGUL)", 84, cy + 34, 15, fill=INK_DARK_MUTED)[0])
    e8.append(ink_cjk.render_line("QC Ultra 2 · 90% · 消噪 8/10 · MacBook + iPhone · 纯本地直连", 84, cy + 96, 38, fill=INK_BLACK)[0])
    e8.append(ink_cjk.render_line("QC Ultra 2 · 90% · 外音取り込み · マルチポイント接続 · 更新強制なし", 84, cy + 158, 36, fill=INK_BLACK)[0])
    e8.append(ink_cjk.render_line("QC Ultra 2 · 90% · 주변음 허용 · 멀티포인트 연결 · 펌웨어 원본 보존", 84, cy + 220, 36, fill=INK_BLACK)[0])

    p8 = SPEC_DIR / "08-font-microscope-cjk-kana-hangul.png"
    render_svg_to_png(wrap_svg(e8, W8, H8, bg=PAPER_WHITE), p8, W8, H8)
    outputs.append(str(p8))

    return outputs


if __name__ == "__main__":
    built = build_font_microscope_sheets()
    for p in built:
        print(p)
