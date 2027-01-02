#!/usr/bin/env python3
"""Pure Monochrome Black & White physical letterpress circular ink stamp generator.

Renders high-DPI transparent PNG seals (540x540) strictly in pure black ink (#111111) for
light paper and pure off-white ink (#F5F5F5) for dark mode — zero red or chromatic colors.

Supports:
1. Universal Language-Neutral Emblem Seal (`center_lines=()`): draws a large crisp hand-drawn
   headphone + offline shield emblem inside broken letterpress rings (works in any language).
2. Localized Multilingual Seals (`en`, `zh-Hans`, `zh-Hant`, `ja`, `ko`, `de`, `fr`, `es`, `pl`, `ru`).
"""

from __future__ import annotations

import math
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

STAMP_INKS: dict[str, tuple[int, int, int]] = {
    "black": (0x11, 0x11, 0x11),  # Pure black ink on white paper
    "white": (0xF5, 0xF5, 0xF5),  # Pure chalk white ink on dark mode background
}


class _LCG:
    def __init__(self, seed: int) -> None:
        self.state = seed & 0xFFFFFFFF

    def unit(self) -> float:
        self.state = (self.state * 1664525 + 1013904223) & 0xFFFFFFFF
        return self.state / 4294967295.0


def _pixel_hash(x: int, y: int, seed: int) -> float:
    n = ((x * 374761393) + (y * 668265263) + (seed * 2147483647)) & 0xFFFFFFFF
    n = ((n ^ (n >> 13)) * 1274126177) & 0xFFFFFFFF
    n = (n ^ (n >> 16)) & 0xFFFFFFFF
    return (n & 0xFFFF) / 65535.0


def _value_noise_2d(x: float, y: float, seed: int) -> float:
    xi = int(math.floor(x))
    yi = int(math.floor(y))
    xf = x - xi
    yf = y - yi
    u = xf * xf * (3.0 - 2.0 * xf)
    v = yf * yf * (3.0 - 2.0 * yf)
    n00 = _pixel_hash(xi, yi, seed)
    n10 = _pixel_hash(xi + 1, yi, seed)
    n01 = _pixel_hash(xi, yi + 1, seed)
    n11 = _pixel_hash(xi + 1, yi + 1, seed)
    nx0 = n00 + (n10 - n00) * u
    nx1 = n01 + (n11 - n01) * u
    return nx0 + (nx1 - nx0) * v


def _draw_broken_ring(
    draw: ImageDraw.ImageDraw,
    cx: float,
    cy: float,
    diameter: float,
    width: int,
    gray: int,
    breaks: int,
    rng: _LCG,
) -> None:
    r = diameter * 0.5
    bbox = [cx - r, cy - r, cx + r, cy + r]
    cur_deg = rng.unit() * 360.0
    span_total = 0.0
    seg_deg = 360.0 / max(1, breaks)
    while span_total < 360.0:
        gap = 1.6 + rng.unit() * 2.8
        arc_len = min(360.0 - span_total, seg_deg * (0.75 + rng.unit() * 0.45)) - gap
        if arc_len > 2.0:
            draw.arc(bbox, start=cur_deg, end=cur_deg + arc_len, fill=gray, width=width)
        cur_deg += arc_len + gap
        span_total += arc_len + gap


def _draw_arc_text(
    base_img: Image.Image,
    text: str,
    cx: float,
    cy: float,
    radius: float,
    center_deg: float,
    step_deg: float,
    font: ImageFont.FreeTypeFont,
    clockwise: bool,
    gray: int,
) -> None:
    chars = list(text)
    if not chars:
        return
    total_span = step_deg * (len(chars) - 1)
    start_deg = (center_deg - total_span * 0.5) if clockwise else (center_deg + total_span * 0.5)

    for idx, ch in enumerate(chars):
        deg = start_deg + (idx * step_deg if clockwise else -idx * step_deg)
        rad = math.radians(deg)
        px = cx + radius * math.cos(rad)
        py = cy + radius * math.sin(rad)
        rot = -(deg + 90.0) if clockwise else -(deg - 90.0)

        tile = Image.new("L", (96, 96), 0)
        td = ImageDraw.Draw(tile)
        bb = td.textbbox((0, 0), ch, font=font)
        tw, th = bb[2] - bb[0], bb[3] - bb[1]
        td.text((48 - tw * 0.5 - bb[0], 48 - th * 0.5 - bb[1]), ch, fill=gray, font=font)
        rotated = tile.rotate(rot, resample=Image.Resampling.BICUBIC, expand=False)
        base_img.paste(
            Image.new("L", (96, 96), gray),
            (int(round(px - 48)), int(round(py - 48))),
            rotated,
        )


def _draw_center_headphone_emblem(draw: ImageDraw.ImageDraw, cx: float, cy: float, gray: int, scale: float = 1.0) -> None:
    r_arch = 31.5 * scale
    w_line = max(3, int(round(4 * scale)))
    draw.arc([cx - r_arch, cy - 39.5 * scale, cx + r_arch, cy + 23.5 * scale], start=180, end=360, fill=gray, width=w_line)
    draw.arc([cx - r_arch * 0.72, cy - 31.0 * scale, cx + r_arch * 0.72, cy + 14.0 * scale], start=205, end=335, fill=gray, width=max(2, w_line - 1))
    draw.rounded_rectangle([cx - 40 * scale, cy - 8 * scale, cx - 23 * scale, cy + 24 * scale], radius=8 * scale, outline=gray, width=w_line)
    draw.rounded_rectangle([cx + 23 * scale, cy - 8 * scale, cx + 40 * scale, cy + 24 * scale], radius=8 * scale, outline=gray, width=w_line)


def generate_letterpress_stamp(
    out_png: Path,
    cjk_font_path: Path,
    latin_font_path: Path,
    top_arc: str = "LOCAL BLUETOOTH · NO CLOUD",
    bottom_arc: str = "INDEPENDENT TOOL · V1.0",
    center_lines: tuple[str, ...] = (),
    ink_name: str = "black",
    seed: int = 20270102,
    size: int = 540,
) -> None:
    """Render a 540x540 pure monochrome transparent PNG letterpress ink seal."""
    base = 540
    cx = cy = base * 0.5
    rng = _LCG(seed)

    coverage = Image.new("L", (base, base), 0)
    protect = Image.new("L", (base, base), 0)
    cd = ImageDraw.Draw(coverage)
    pd = ImageDraw.Draw(protect)

    _draw_broken_ring(cd, cx, cy, 508, 4, 246, breaks=7, rng=rng)
    _draw_broken_ring(cd, cx, cy, 484, 2, 214, breaks=9, rng=rng)
    _draw_broken_ring(cd, cx, cy, 412, 2, 224, breaks=6, rng=rng)

    pd.ellipse([cx - 246, cy - 246, cx + 246, cy + 246], outline=220, width=44)

    for sx in (cx - 224, cx + 224):
        cd.ellipse([sx - 3.5, cy - 3.5, sx + 3.5, cy + 3.5], fill=236)

    f_arc_top = ImageFont.truetype(str(cjk_font_path), 18 if len(top_arc) > 25 else 20)
    f_arc_bot = ImageFont.truetype(str(cjk_font_path), 18 if len(bottom_arc) > 25 else 20)
    top_step = min(6.4, max(4.8, 152.0 / max(1, len(top_arc))))
    bot_step = min(6.4, max(4.8, 152.0 / max(1, len(bottom_arc))))

    _draw_arc_text(coverage, top_arc, cx, cy, radius=224, center_deg=-90, step_deg=top_step, font=f_arc_top, clockwise=True, gray=242)
    _draw_arc_text(coverage, bottom_arc, cx, cy, radius=224, center_deg=90, step_deg=bot_step, font=f_arc_bot, clockwise=False, gray=242)

    if not center_lines:
        # Language-neutral universal emblem seal: large crisp headphone + offline checkmark shield below!
        _draw_center_headphone_emblem(cd, cx, cy - 24, 246, scale=1.85)
        cd.line([(cx - 46, cy + 48), (cx + 46, cy + 48)], fill=215, width=2)
        f_num = ImageFont.truetype(str(latin_font_path), 28)
        lbl = "100% BLE"
        bb = cd.textbbox((0, 0), lbl, font=f_num)
        cd.text((cx - (bb[2] - bb[0]) * 0.5 - bb[0], cy + 68 - bb[1]), lbl, fill=244, font=f_num)
    else:
        _draw_center_headphone_emblem(cd, cx, cy - 72, 244, scale=1.05)
        cd.line([(cx - 34, cy - 24), (cx + 34, cy - 24)], fill=215, width=2)
        # Auto-fit font size so 2 center lines fill ~240px width cleanly and sit dead-center vertically!
        f_sz = 36
        f_center = ImageFont.truetype(str(cjk_font_path), f_sz)
        while f_sz > 22:
            max_tw = max(cd.textbbox((0, 0), ln, font=f_center)[2] - cd.textbbox((0, 0), ln, font=f_center)[0] for ln in center_lines)
            if max_tw <= 248:
                break
            f_sz -= 2
            f_center = ImageFont.truetype(str(cjk_font_path), f_sz)
        line_gap = 18
        line_bbs = [cd.textbbox((0, 0), ln, font=f_center) for ln in center_lines]
        total_h = sum(bb[3] - bb[1] for bb in line_bbs) + line_gap * (len(center_lines) - 1)
        cur_y = (cy + 50) - total_h * 0.5
        for ln, bb in zip(center_lines, line_bbs):
            tw, th = bb[2] - bb[0], bb[3] - bb[1]
            cd.text((cx - tw * 0.5 - bb[0], cur_y - bb[1]), ln, fill=248, font=f_center)
            cur_y += th + line_gap
        cd.line([(cx - 34, cy + 124), (cx + 34, cy + 124)], fill=215, width=2)

    tilt = -2.0 + (rng.unit() - 0.5) * 0.8
    coverage = coverage.rotate(tilt, resample=Image.Resampling.BICUBIC)
    protect = protect.rotate(tilt, resample=Image.Resampling.BICUBIC)

    cov_bytes = coverage.tobytes()
    prot_bytes = protect.tobytes()
    rgb = STAMP_INKS.get(ink_name, STAMP_INKS["black"])
    rgba = bytearray(base * base * 4)

    grad_ang = (seed % 360) * math.pi / 180.0
    grad_x, grad_y = math.cos(grad_ang), math.sin(grad_ang)
    inv_s = 1.0 / base

    for y in range(base):
        row = y * base
        ny = y * inv_s - 0.5
        for x in range(base):
            idx = row + x
            c = cov_bytes[idx]
            alpha_out = 0
            if c == 0:
                if 0 < x < base - 1 and 0 < y < base - 1:
                    nmax = max(cov_bytes[idx - 1], cov_bytes[idx + 1], cov_bytes[idx - base], cov_bytes[idx + base])
                    if nmax > 170:
                        h = _pixel_hash(x, y, seed + 17)
                        if h > 0.90:
                            wick = 0.16 + (h - 0.90) * 2.5
                            alpha_out = min(255, max(0, int(round(wick * 255.0))))
            else:
                if 0 < x < base - 1 and 0 < y < base - 1:
                    nmin = min(cov_bytes[idx - 1], cov_bytes[idx + 1], cov_bytes[idx - base], cov_bytes[idx + base])
                    is_edge = (c < 238) or (c - nmin > 42)
                else:
                    is_edge = True

                density = c / 255.0
                if is_edge:
                    density = min(1.0, density * 1.14 + 0.04)
                else:
                    density *= 0.90

                prot = prot_bytes[idx] / 255.0
                grain_amp = 0.14 * (1.0 - prot) + 0.04 * prot
                fine = _pixel_hash(x, y, seed + 53)
                coarse = _value_noise_2d(x * 0.22, y * 0.22, seed + 97)
                tooth = fine * 0.6 + coarse * 0.4
                mottling = 1.0 - max(0.0, (0.58 - tooth) * 2.25) * grain_amp

                nx = x * inv_s - 0.5
                proj = nx * grad_x + ny * grad_y
                pressure = min(1.0, max(0.86, 0.94 + proj * 0.14))
                alpha_out = min(255, max(0, int(round(density * mottling * pressure * 255.0))))

            if alpha_out > 0:
                o = idx * 4
                rgba[o] = rgb[0]
                rgba[o + 1] = rgb[1]
                rgba[o + 2] = rgb[2]
                rgba[o + 3] = alpha_out

    stamp_img = Image.frombytes("RGBA", (base, base), bytes(rgba))
    if size != base:
        stamp_img = stamp_img.resize((size, size), resample=Image.Resampling.LANCZOS)
    out_png.parent.mkdir(parents=True, exist_ok=True)
    stamp_img.save(out_png)
