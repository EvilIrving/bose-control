#!/usr/bin/env python3
"""SIL OFL 1.1 Outline-to-Handcraft vector stylizer for Kana, Hangul, and rare CJK glyphs.

Extracts TrueType/CFF contours from an SIL Open Font License 1.1 handwritten source font
(`Xiaolai-Regular.ttf` / `LXGWWenKai-Regular.ttf`), normalizes to 1000 UPM, and applies our
HEYTEA '拙趣' organic hand-tremor (`ink`) or double-traced 6B dry-graphite (`pencil`) vector
transformation via `skia-pathops`.

License cleanliness:
Only reads SIL OFL 1.1 fonts and returns copyright/license metadata strings to embed in the
output CJK/Kana/Hangul font's `name` table (`nameID 0` & `nameID 13`).
"""

from __future__ import annotations

import math
import random
from pathlib import Path
from typing import Sequence

import pathops
from fontTools.pens.recordingPen import RecordingPen
from fontTools.ttLib import TTFont

OFL_COPYRIGHT_NOTICE = (
    "Quiet Sketch Global CJK/Kana/Hangul Subset. "
    "Portions derived from Xiaolai / Kose Font (Copyright 2020-2024 LXGW, Copyright 2014 Nozomi Seto) "
    "under the SIL Open Font License, Version 1.1."
)
OFL_LICENSE_TEXT = (
    "This Font Software is licensed under the SIL Open Font License, Version 1.1. "
    "https://scripts.sil.org/OFL"
)

CANDIDATE_OFL_FONTS = [
    Path.home() / "Library/Fonts/Xiaolai-Regular.ttf",
    Path("/Users/cain/Documents/code/growth/assets/fonts/Xiaolai/Xiaolai-Regular.ttf"),
    Path.home() / "Library/Fonts/LXGWWenKai-Regular.ttf",
]


class OFLOutlineStylizer:
    def __init__(self, target_upm: int = 1000) -> None:
        self.target_upm = target_upm
        self._font: TTFont | None = None
        self._cmap: dict[int, str] = {}
        self._glyph_set = None
        self._hmtx = None
        self._scale = 1.0
        for p in CANDIDATE_OFL_FONTS:
            if p.exists():
                self._font = TTFont(str(p))
                self._cmap = self._font.getBestCmap() or {}
                self._glyph_set = self._font.getGlyphSet()
                self._hmtx = self._font["hmtx"].metrics
                src_upm = self._font["head"].unitsPerEm
                self._scale = target_upm / float(src_upm)
                break

    def has_char(self, ch: str) -> bool:
        return ord(ch) in self._cmap

    def _flatten_contours(self, gname: str, max_seg_upm: float = 15.0) -> list[list[tuple[float, float]]]:
        if self._glyph_set is None:
            return []
        rec = RecordingPen()
        self._glyph_set[gname].draw(rec)
        sc = self._scale

        def xf(pt: tuple[float, float]) -> tuple[float, float]:
            return (pt[0] * sc, pt[1] * sc)

        def subdiv(p0: tuple[float, float], p1: tuple[float, float]) -> list[tuple[float, float]]:
            dx, dy = p1[0] - p0[0], p1[1] - p0[1]
            dist = math.hypot(dx, dy)
            if dist <= max_seg_upm or dist < 1e-4:
                return [p1]
            n = max(1, int(math.ceil(dist / max_seg_upm)))
            return [(p0[0] + dx * i / n, p0[1] + dy * i / n) for i in range(1, n + 1)]

        def flat_quad(p0, p1, p2) -> list[tuple[float, float]]:
            est = math.hypot(p1[0] - p0[0], p1[1] - p0[1]) + math.hypot(p2[0] - p1[0], p2[1] - p1[1])
            steps = max(2, int(math.ceil(est / max_seg_upm)))
            out = []
            for i in range(1, steps + 1):
                t = i / steps
                mt = 1.0 - t
                out.append((mt * mt * p0[0] + 2 * mt * t * p1[0] + t * t * p2[0],
                            mt * mt * p0[1] + 2 * mt * t * p1[1] + t * t * p2[1]))
            return out

        def flat_cubic(p0, p1, p2, p3) -> list[tuple[float, float]]:
            est = (math.hypot(p1[0] - p0[0], p1[1] - p0[1])
                   + math.hypot(p2[0] - p1[0], p2[1] - p1[1])
                   + math.hypot(p3[0] - p2[0], p3[1] - p2[1]))
            steps = max(3, int(math.ceil(est / max_seg_upm)))
            out = []
            for i in range(1, steps + 1):
                t = i / steps
                mt = 1.0 - t
                out.append((
                    mt**3 * p0[0] + 3 * mt**2 * t * p1[0] + 3 * mt * t**2 * p2[0] + t**3 * p3[0],
                    mt**3 * p0[1] + 3 * mt**2 * t * p1[1] + 3 * mt * t**2 * p2[1] + t**3 * p3[1],
                ))
            return out

        contours: list[list[tuple[float, float]]] = []
        cur: list[tuple[float, float]] = []
        start_pt = None
        last_pt = None

        for op, args in rec.value:
            if op == "moveTo":
                if len(cur) >= 3:
                    contours.append(cur)
                p = xf(args[0])
                start_pt = p
                last_pt = p
                cur = [p]
            elif op == "lineTo":
                p = xf(args[0])
                if last_pt is not None:
                    cur.extend(subdiv(last_pt, p))
                else:
                    cur.append(p)
                last_pt = p
            elif op == "qCurveTo":
                pts = [xf(a) if a is not None else None for a in args]
                if not pts:
                    continue
                if pts[-1] is None:
                    off = [a for a in pts[:-1] if a is not None]
                    if len(off) < 2:
                        continue
                    c0 = ((off[-1][0] + off[0][0]) * 0.5, (off[-1][1] + off[0][1]) * 0.5)
                    cur = [c0]
                    start_pt = c0
                    for i, ctrl in enumerate(off):
                        nxt_c = off[(i + 1) % len(off)]
                        mid = ((ctrl[0] + nxt_c[0]) * 0.5, (ctrl[1] + nxt_c[1]) * 0.5)
                        cur.extend(flat_quad(c0, ctrl, mid))
                        c0 = mid
                    last_pt = c0
                else:
                    off = [a for a in pts[:-1] if a is not None]
                    end = pts[-1]
                    assert end is not None
                    c0 = last_pt or start_pt or (0.0, 0.0)
                    for i, ctrl in enumerate(off):
                        nxt = ((ctrl[0] + off[i + 1][0]) * 0.5, (ctrl[1] + off[i + 1][1]) * 0.5) if i + 1 < len(off) else end
                        cur.extend(flat_quad(c0, ctrl, nxt))
                        c0 = nxt
                    last_pt = end
            elif op == "curveTo":
                c0 = last_pt or start_pt or (0.0, 0.0)
                c1, c2, end = xf(args[0]), xf(args[1]), xf(args[2])
                cur.extend(flat_cubic(c0, c1, c2, end))
                last_pt = end
            elif op in ("closePath", "endPath"):
                if len(cur) >= 3 and start_pt is not None and last_pt is not None:
                    if math.hypot(start_pt[0] - last_pt[0], start_pt[1] - last_pt[1]) > 0.5:
                        cur.extend(subdiv(last_pt, start_pt))
                    contours.append(cur)
                cur = []
                start_pt = None
                last_pt = None

        if len(cur) >= 3:
            contours.append(cur)
        return contours

    def _normalized_contours(self, gname: str, max_seg_upm: float = 16.0) -> list[list[tuple[float, float]]]:
        """Flatten glyph and normalize contour winding via pathops (CCW outer, CW holes) so
        normal vector (+dy, -dx) ALWAYS points outward from ink on every contour and counter!
        """
        raw_contours = self._flatten_contours(gname, max_seg_upm=max_seg_upm)
        if not raw_contours:
            return []
        raw_p = pathops.Path()
        pen = raw_p.getPen()
        for pts in raw_contours:
            if len(pts) >= 3:
                pen.moveTo(pts[0])
                for pt in pts[1:]:
                    pen.lineTo(pt)
                pen.closePath()
        try:
            norm_p = pathops.simplify(raw_p, fix_winding=True, clockwise=False)
        except pathops.PathOpsError:
            norm_p = raw_p

        out: list[list[tuple[float, float]]] = []
        cur: list[tuple[float, float]] = []
        for verb, pts in norm_p.segments:
            if verb == "moveTo":
                if len(cur) >= 3:
                    out.append(cur)
                cur = [pts[0]]
            elif verb == "lineTo":
                cur.append(pts[0])
            elif verb in ("qCurveTo", "curveTo"):
                for pt in pts:
                    if pt is not None:
                        cur.append(pt)
            elif verb == "close":
                if len(cur) >= 3:
                    out.append(cur)
                cur = []
        if len(cur) >= 3:
            out.append(cur)
        return out

    @staticmethod
    def _offset_and_perturb_normalized(
        norm_contours: Sequence[Sequence[tuple[float, float]]],
        rng: random.Random,
        offset_upm: float,
        amp: float,
        rot_deg: float,
        dx: float = 0.0,
        dy: float = 0.0,
        pivot: tuple[float, float] = (500.0, 360.0),
    ) -> pathops.Path:
        """Fast (~0.6ms/glyph) deterministic ink slimming (offset_upm < 0) or bolding (offset_upm > 0)
        with subtle HEYTEA organic pen warmth.
        """
        p = pathops.Path()
        pen = p.getPen()
        rad = math.radians(rot_deg)
        cr, sr = math.cos(rad), math.sin(rad)
        px, py = pivot

        for pts in norm_contours:
            m = len(pts)
            if m < 3:
                continue
            ph1 = rng.uniform(0, math.tau)
            ph2 = rng.uniform(0, math.tau)
            out: list[tuple[float, float]] = []
            for i in range(m):
                p_prev = pts[(i - 1) % m]
                p_next = pts[(i + 1) % m]
                tx, ty = p_next[0] - p_prev[0], p_next[1] - p_prev[1]
                tl = math.hypot(tx, ty) or 1.0
                # For clockwise=False normalized paths, (+ty/tl, -tx/tl) points outward from ink on BOTH outer & holes!
                nx, ny = ty / tl, -tx / tl
                t = i / m
                wave = math.sin(t * math.tau * 2.0 + ph1) * 0.62 + math.sin(t * math.tau * 4.0 + ph2) * 0.38
                disp = offset_upm + wave * amp + rng.uniform(-amp * 0.16, amp * 0.16)
                x = pts[i][0] + nx * disp
                y = pts[i][1] + ny * disp
                rx = px + (x - px) * cr - (y - py) * sr + dx
                ry = py + (x - px) * sr + (y - py) * cr + dy
                out.append((rx, ry))

            pen.moveTo(out[0])
            for pt in out[1:]:
                pen.lineTo(pt)
            pen.closePath()
        try:
            return pathops.simplify(p, fix_winding=True, clockwise=False)
        except pathops.PathOpsError:
            return p

    def stylize_glyph(self, ch: str, style: str = "ink", seed: int = 2027) -> tuple[pathops.Path, int]:
        cp = ord(ch)
        if cp not in self._cmap or self._hmtx is None:
            return pathops.Path(), 960
        gname = self._cmap[cp]
        raw_adv, _ = self._hmtx[gname]
        adv = max(260, int(round(raw_adv * self._scale)))
        norm_contours = self._normalized_contours(gname, max_seg_upm=16.0)
        if not norm_contours:
            return pathops.Path(), adv

        rng = random.Random(seed ^ (cp * 2654435761))
        piv = (adv * 0.5, 360.0)

        if style == "bold":
            # True UI Bold (700) weight: +6.2 UPM dilated ink stroke, calm pen warmth, open counters
            p_bold = self._offset_and_perturb_normalized(
                norm_contours,
                rng,
                offset_upm=6.2,
                amp=2.0,
                rot_deg=rng.uniform(-0.55, 0.55),
                dx=rng.uniform(-1.5, 1.5),
                dy=rng.uniform(-2.0, 2.0),
                pivot=piv,
            )
            return p_bold, adv

        if style == "ink":
            # Unified UI Regular (400) weight: -3.8 UPM crisp ink stroke matching redesigned Latin Regular
            p_reg = self._offset_and_perturb_normalized(
                norm_contours,
                rng,
                offset_upm=-3.8,
                amp=2.3,
                rot_deg=rng.uniform(-0.75, 0.75),
                dx=rng.uniform(-2.0, 2.0),
                dy=rng.uniform(-2.5, 2.5),
                pivot=piv,
            )
            return p_reg, adv

        # `pencil`: counter-safe dry-lead main pass + tight offset graphite double-trace
        p_main = self._offset_and_perturb_normalized(
            norm_contours, rng, offset_upm=-5.8, amp=2.6, rot_deg=rng.uniform(-0.7, 0.7), pivot=piv
        )
        p_ghost = self._offset_and_perturb_normalized(
            norm_contours,
            rng,
            offset_upm=-8.4,
            amp=3.4,
            rot_deg=rng.uniform(-1.2, 1.2),
            dx=rng.uniform(7.0, 10.5) * (1.0 if rng.random() > 0.3 else -1.0),
            dy=rng.uniform(-7.0, -4.0),
            pivot=piv,
        )
        u = pathops.Path()
        try:
            pathops.union([p_main, p_ghost], u.getPen(), clockwise=False)
            return pathops.simplify(u, fix_winding=True, clockwise=False), adv
        except pathops.PathOpsError:
            return p_main, adv
