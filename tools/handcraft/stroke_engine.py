#!/usr/bin/env python3
"""HEYTEA-inspired '拙趣' hand-drawn vector stroke physics & UI component primitive engine.

Provides three optically tuned hand-drawn brush profiles:
- `ink`: Confident single-line felt/fountain ink stroke (organic curve + crisp turns, slight dwell/taper).
- `pencil`: Dry 6B graphite sketch stroke (paper-tooth edge chatter + subtle secondary side-lead trace).
- `micro`: Razor-clean hand-drawn monoline brush calibrated for 16px-32px UI icons & macOS menu bar templates.

Also provides deterministic vector primitive generators for hand-drawn UI components:
cards, capsules, circles, toggles, discrete tick sliders, multi-band EQ rails, segmented selectors,
bottom half-sheets, and off-register subtle paper washes.
"""

from __future__ import annotations

import math
import random
from pathlib import Path
from typing import Iterable, Sequence

import pathops
import resvg_py

Pt = tuple[float, float]
Stroke = list[Pt]

# HEYTEA "拙趣" Pure Black & White Monochrome Palette (Strict R == G == B achromatic tones)
INK_BLACK = "#111111"
INK_DARK_MUTED = "#767676"
HAIRLINE_GRAY = "#E6E6E6"
PAPER_WHITE = "#FFFFFF"
PAPER_WARM = "#F6F6F6"
DARK_BG = "#0D0D0D"
DARK_INK = "#F5F5F5"

# Pure neutral achromatic ink-wash grays (zero chromatic color tint)
WASH_CREAM = "#EFEFEF"
WASH_SAGE = "#EAEAEA"
WASH_MIST = "#F2F2F2"
WASH_APRICOT = "#EBEBEB"
STAMP_VERMILION = "#111111"


# ---------------------------------------------------------------------------
# 1. Parametric Curve & Trajectory Helpers
# ---------------------------------------------------------------------------

def cubic_pts(p0: Pt, p1: Pt, p2: Pt, p3: Pt, steps: int = 28) -> Stroke:
    out: Stroke = []
    for i in range(steps + 1):
        t = i / steps
        mt = 1.0 - t
        out.append((
            mt**3 * p0[0] + 3 * mt**2 * t * p1[0] + 3 * mt * t**2 * p2[0] + t**3 * p3[0],
            mt**3 * p0[1] + 3 * mt**2 * t * p1[1] + 3 * mt * t**2 * p2[1] + t**3 * p3[1],
        ))
    return out


def quad_pts(p0: Pt, p1: Pt, p2: Pt, steps: int = 22) -> Stroke:
    out: Stroke = []
    for i in range(steps + 1):
        t = i / steps
        mt = 1.0 - t
        out.append((
            mt**2 * p0[0] + 2 * mt * t * p1[0] + t**2 * p2[0],
            mt**2 * p0[1] + 2 * mt * t * p1[1] + t**2 * p2[1],
        ))
    return out


def arc_pts(
    cx: float,
    cy: float,
    rx: float,
    ry: float,
    a0_deg: float,
    a1_deg: float,
    steps: int = 32,
    rot_deg: float = 0.0,
) -> Stroke:
    pts: Stroke = []
    rad_rot = math.radians(rot_deg)
    cr, sr = math.cos(rad_rot), math.sin(rad_rot)
    for i in range(steps + 1):
        a = math.radians(a0_deg + (a1_deg - a0_deg) * (i / steps))
        lx = rx * math.cos(a)
        ly = ry * math.sin(a)
        pts.append((cx + lx * cr - ly * sr, cy + lx * sr + ly * cr))
    return pts


def poly_pts(points: Sequence[Pt], step_len: float = 8.0) -> Stroke:
    if len(points) < 2:
        return list(points)
    out: Stroke = [points[0]]
    for i in range(len(points) - 1):
        p0, p1 = points[i], points[i + 1]
        dist = math.hypot(p1[0] - p0[0], p1[1] - p0[1])
        n = max(2, int(math.ceil(dist / max(1.0, step_len))))
        for j in range(1, n + 1):
            t = j / n
            out.append((p0[0] + (p1[0] - p0[0]) * t, p0[1] + (p1[1] - p0[1]) * t))
    return out


def chaikin_smooth(pts: Sequence[Pt], iterations: int = 2, closed: bool = False) -> Stroke:
    cur = list(pts)
    if len(cur) < 3:
        return cur
    for _ in range(iterations):
        if closed:
            nxt: Stroke = []
            m = len(cur)
            for i in range(m):
                p0, p1 = cur[i], cur[(i + 1) % m]
                nxt.append((0.75 * p0[0] + 0.25 * p1[0], 0.75 * p0[1] + 0.25 * p1[1]))
                nxt.append((0.25 * p0[0] + 0.75 * p1[0], 0.25 * p0[1] + 0.75 * p1[1]))
            cur = nxt
        else:
            nxt = [cur[0]]
            for i in range(len(cur) - 1):
                p0, p1 = cur[i], cur[i + 1]
                nxt.append((0.75 * p0[0] + 0.25 * p1[0], 0.75 * p0[1] + 0.25 * p1[1]))
                nxt.append((0.25 * p0[0] + 0.75 * p1[0], 0.25 * p0[1] + 0.75 * p1[1]))
            nxt.append(cur[-1])
            cur = nxt
    if closed and cur:
        cur.append(cur[0])
    return cur


def resample_polyline(pts: Sequence[Pt], step: float = 4.0) -> Stroke:
    if len(pts) < 2:
        return list(pts)
    dists = [0.0]
    for i in range(1, len(pts)):
        dists.append(dists[-1] + math.hypot(pts[i][0] - pts[i - 1][0], pts[i][1] - pts[i - 1][1]))
    total = dists[-1]
    if total < 1e-4:
        return [pts[0]]
    n = max(4, int(math.ceil(total / max(0.25, step))))
    out: Stroke = []
    j = 0
    for k in range(n + 1):
        target = total * (k / n)
        while j < len(dists) - 2 and dists[j + 1] < target:
            j += 1
        seg = dists[j + 1] - dists[j]
        t = 0.0 if seg < 1e-6 else (target - dists[j]) / seg
        out.append((
            pts[j][0] + (pts[j + 1][0] - pts[j][0]) * t,
            pts[j][1] + (pts[j + 1][1] - pts[j][1]) * t,
        ))
    return out


def transform_stroke(
    pts: Sequence[Pt],
    tx: float = 0.0,
    ty: float = 0.0,
    sx: float = 1.0,
    sy: float | None = None,
    rot_deg: float = 0.0,
    pivot: Pt = (0.0, 0.0),
) -> Stroke:
    if sy is None:
        sy = sx
    rad = math.radians(rot_deg)
    cr, sr = math.cos(rad), math.sin(rad)
    px, py = pivot
    out: Stroke = []
    for x, y in pts:
        dx = (x - px) * sx
        dy = (y - py) * sy
        rx = dx * cr - dy * sr
        ry = dx * sr + dy * cr
        out.append((px + rx + tx, py + ry + ty))
    return out


# ---------------------------------------------------------------------------
# 2. Boolean Path Operations (skia-pathops)
# ---------------------------------------------------------------------------

def polygon_to_path(pts: Sequence[Pt], clockwise: bool = False) -> pathops.Path:
    p = pathops.Path()
    if len(pts) < 3:
        return p
    area = 0.5 * sum(
        pts[i][0] * pts[(i + 1) % len(pts)][1] - pts[(i + 1) % len(pts)][0] * pts[i][1]
        for i in range(len(pts))
    )
    if abs(area) < 1e-5:
        return p
    ordered = list(pts)
    if (area > 0 and clockwise) or (area < 0 and not clockwise):
        ordered.reverse()
    pen = p.getPen()
    pen.moveTo(ordered[0])
    for pt in ordered[1:]:
        pen.lineTo(pt)
    pen.closePath()
    return p


def safe_op(a: pathops.Path, b: pathops.Path, op: pathops.PathOp) -> pathops.Path:
    if b.bounds is None:
        return a
    if a.bounds is None and op == pathops.PathOp.UNION:
        try:
            return pathops.simplify(b, fix_winding=True, clockwise=False)
        except pathops.PathOpsError:
            return b
    try:
        return pathops.op(a, b, op, fix_winding=True, keep_starting_points=False)
    except TypeError:
        try:
            return pathops.op(a, b, op)
        except pathops.PathOpsError:
            try:
                return pathops.op(pathops.simplify(a), pathops.simplify(b), op)
            except pathops.PathOpsError:
                return a
    except pathops.PathOpsError:
        try:
            return pathops.op(pathops.simplify(a), pathops.simplify(b), op)
        except pathops.PathOpsError:
            return a


def union_paths(paths: Iterable[pathops.Path]) -> pathops.Path:
    valid = [p for p in paths if p is not None and p.bounds is not None]
    if not valid:
        return pathops.Path()
    cur = valid
    while len(cur) > 1:
        nxt: list[pathops.Path] = []
        for i in range(0, len(cur), 2):
            if i + 1 < len(cur):
                u = pathops.Path()
                try:
                    pathops.union([cur[i], cur[i + 1]], u.getPen(), clockwise=False)
                    nxt.append(u)
                except pathops.PathOpsError:
                    nxt.append(safe_op(cur[i], cur[i + 1], pathops.PathOp.UNION))
            else:
                nxt.append(cur[i])
        cur = nxt
    try:
        return pathops.simplify(cur[0], fix_winding=True, clockwise=False)
    except pathops.PathOpsError:
        return cur[0]


def dot_path(cx: float, cy: float, rx: float, ry: float, rng: random.Random, sides: int = 10) -> pathops.Path:
    pts: Stroke = []
    rot = rng.uniform(0, math.tau)
    for i in range(sides):
        a = rot + math.tau * i / sides
        r_jit = rng.uniform(0.88, 1.12)
        pts.append((cx + math.cos(a) * rx * r_jit, cy + math.sin(a) * ry * r_jit))
    return polygon_to_path(pts)


# ---------------------------------------------------------------------------
# 3. Hand-Drawn Brush Physics (`ink`, `pencil`, `micro`)
# ---------------------------------------------------------------------------

def is_closed_stroke(pts: Sequence[Pt], tol: float = 1.5) -> bool:
    return len(pts) > 4 and math.hypot(pts[0][0] - pts[-1][0], pts[0][1] - pts[-1][1]) <= tol


def stroke_to_hand_path(
    stroke: Sequence[Pt],
    rng: random.Random,
    style: str = "ink",
    half_w: float = 2.0,
    wobble_scale: float = 1.0,
    taper_ends: bool = False,
) -> pathops.Path:
    """Convert a centerline trajectory into a variable-width organic vector outline.

    Coordinates are scale-invariant: internally normalized to half_w so the same engine
    works identically on 24x24 icons (half_w=0.95), 240x240 device sketches (half_w=2.6),
    1024x1024 AppIcons (half_w=16.0), and 1000-UPM font glyphs (half_w=20.0).
    """
    res = pathops.Path()
    if len(stroke) == 0:
        return res
    if len(stroke) == 1:
        return dot_path(stroke[0][0], stroke[0][1], half_w * 1.18, half_w * 1.08, rng)

    step = max(0.35, half_w * (0.42 if style == "pencil" else 0.50))
    closed = is_closed_stroke(stroke, tol=half_w * 0.65)
    pts = resample_polyline(stroke, step=step)
    n = len(pts)
    if n < 2:
        return dot_path(pts[0][0], pts[0][1], half_w, half_w, rng)

    f_low = rng.uniform(1.1, 2.3)
    f_mid = rng.uniform(3.4, 6.2)
    f_tooth_l = rng.uniform(13.0, 24.0)
    f_tooth_r = rng.uniform(14.0, 26.0)
    ph1, ph2, ph3, ph4 = [rng.uniform(0, math.tau) for _ in range(4)]

    if style == "micro":
        tremor_amp = half_w * 0.16 * wobble_scale
        tooth_amp = half_w * 0.045 * wobble_scale
    elif style == "pencil":
        tremor_amp = half_w * 0.30 * wobble_scale
        tooth_amp = half_w * 0.22 * wobble_scale
    else:  # "ink" — HEYTEA confident single-line stroke
        tremor_amp = half_w * 0.24 * wobble_scale
        tooth_amp = half_w * 0.095 * wobble_scale

    left_pts: Stroke = []
    right_pts: Stroke = []
    centers: Stroke = []
    widths: list[float] = []

    for i in range(n):
        t = i / max(1, n - 1)
        if closed:
            p_prev = pts[(i - 1) % (n - 1)]
            p_next = pts[(i + 1) % (n - 1)]
            dx, dy = p_next[0] - p_prev[0], p_next[1] - p_prev[1]
        elif i == 0:
            dx, dy = pts[1][0] - pts[0][0], pts[1][1] - pts[0][1]
        elif i == n - 1:
            dx, dy = pts[-1][0] - pts[-2][0], pts[-1][1] - pts[-2][1]
        else:
            dx, dy = pts[i + 1][0] - pts[i - 1][0], pts[i + 1][1] - pts[i - 1][1]
        ln = math.hypot(dx, dy) + 1e-6
        tx, ty = dx / ln, dy / ln
        nx, ny = -ty, tx

        # Pen slows slightly at corners/curves -> gentle ink pooling ("拙趣" tactile weight)
        turn_boost = 0.0
        if 0 < i < n - 1:
            d0x, d0y = pts[i][0] - pts[i - 1][0], pts[i][1] - pts[i - 1][1]
            d1x, d1y = pts[i + 1][0] - pts[i][0], pts[i + 1][1] - pts[i][1]
            l0, l1 = math.hypot(d0x, d0y) + 1e-6, math.hypot(d1x, d1y) + 1e-6
            cos_a = max(-1.0, min(1.0, (d0x * d1x + d0y * d1y) / (l0 * l1)))
            turn_boost = (1.0 - cos_a) * (0.14 if style == "micro" else 0.24)

        if closed:
            wob = (
                math.sin(t * math.tau * 2.0 + ph1) * 0.62
                + math.sin(t * math.tau * 4.0 + ph2) * 0.38
            ) * tremor_amp
        else:
            wob = (
                math.sin(t * math.tau * f_low + ph1) * 0.65
                + math.sin(t * math.tau * f_mid + ph2) * 0.35
            ) * tremor_amp

        cx = pts[i][0] + nx * wob
        cy = pts[i][1] + ny * wob
        centers.append((cx, cy))

        if closed:
            breath = 0.94 + 0.12 * math.sin(t * math.tau * 2.0 + ph2)
            press = breath + turn_boost * 0.5
        elif taper_ends:
            entry = min(1.0, (t / 0.16) ** 0.6 + 0.22)
            release = min(1.0, ((1.0 - t) / 0.20) ** 0.65 + 0.18)
            breath = 0.92 + 0.14 * math.sin(t * math.pi * 1.6 + ph1)
            press = entry * release * breath + turn_boost
        elif style == "pencil":
            entry = min(1.0, (t / 0.10) ** 0.55 + 0.32)
            release = min(1.0, ((1.0 - t) / 0.14) ** 0.60 + 0.28)
            breath = 0.88 + 0.20 * math.sin(t * math.pi * 1.9 + ph1)
            press = entry * release * breath + turn_boost
        elif style == "micro":
            edge = min(t, 1.0 - t)
            breath = 0.95 + 0.08 * math.sin(t * math.tau * 1.3 + ph2)
            press = (0.86 + 0.14 * min(1.0, edge / 0.09)) * breath + turn_boost
        else:  # "ink"
            dwell = 0.11 * math.exp(-((t - 0.04) / 0.07) ** 2) + 0.10 * math.exp(-((t - 0.96) / 0.07) ** 2)
            squeeze = 0.91 + 0.14 * math.sin(t * math.tau * 1.5 + ph2)
            edge = min(1.0, (min(t, 1.0 - t) / 0.045) ** 0.45 + 0.45)
            press = edge * squeeze + dwell + turn_boost

        hw = max(half_w * 0.25, half_w * press)
        widths.append(hw)

        if closed:
            tooth_l = math.sin(t * math.tau * 12.0 + ph3) * tooth_amp
            tooth_r = math.sin(t * math.tau * 14.0 + ph4) * tooth_amp
        else:
            tooth_l = (
                math.sin(i * 1.75 + ph3) * 0.55
                + math.sin(t * math.tau * f_tooth_l) * 0.45
                + (rng.uniform(-0.45, 0.45) if style == "pencil" else rng.uniform(-0.2, 0.2))
            ) * tooth_amp
            tooth_r = (
                math.sin(i * 2.05 + ph4) * 0.55
                + math.sin(t * math.tau * f_tooth_r) * 0.45
                + (rng.uniform(-0.45, 0.45) if style == "pencil" else rng.uniform(-0.2, 0.2))
            ) * tooth_amp

        wl = max(half_w * 0.20, hw + tooth_l)
        wr = max(half_w * 0.20, hw + tooth_r)
        left_pts.append((cx + nx * wl, cy + ny * wl))
        right_pts.append((cx - nx * wr, cy - ny * wr))

    if closed:
        def signed_area(poly: Sequence[Pt]) -> float:
            return 0.5 * sum(
                poly[k][0] * poly[(k + 1) % len(poly)][1] - poly[(k + 1) % len(poly)][0] * poly[k][1]
                for k in range(len(poly))
            )
        o_pts = left_pts[:-1]
        i_pts = right_pts[:-1]
        if abs(signed_area(o_pts)) < abs(signed_area(i_pts)):
            o_pts, i_pts = i_pts, o_pts
        p_o = polygon_to_path(o_pts, clockwise=False)
        p_i = polygon_to_path(i_pts, clockwise=False)
        ring = pathops.Path()
        try:
            pathops.difference([p_o], [p_i], ring.getPen(), clockwise=False)
            res = ring
        except pathops.PathOpsError:
            res = safe_op(p_o, p_i, pathops.PathOp.DIFFERENCE)
    else:
        cap_start: Stroke = []
        cap_end: Stroke = []
        t0x, t0y = pts[1][0] - pts[0][0], pts[1][1] - pts[0][1]
        l0 = math.hypot(t0x, t0y) + 1e-6
        t0x, t0y = t0x / l0, t0y / l0
        n0x, n0y = -t0y, t0x
        for k in range(1, 6):
            a = math.pi * (k / 6)
            r = widths[0] * (1.0 if style == "micro" else rng.uniform(0.92, 1.06))
            cap_start.append((
                centers[0][0] - n0x * math.cos(a) * r - t0x * math.sin(a) * r,
                centers[0][1] - n0y * math.cos(a) * r - t0y * math.sin(a) * r,
            ))

        t1x, t1y = pts[-1][0] - pts[-2][0], pts[-1][1] - pts[-2][1]
        l1 = math.hypot(t1x, t1y) + 1e-6
        t1x, t1y = t1x / l1, t1y / l1
        n1x, n1y = -t1y, t1x
        for k in range(1, 6):
            a = math.pi * (k / 6)
            r = widths[-1] * (1.0 if style == "micro" else rng.uniform(0.92, 1.06))
            cap_end.append((
                centers[-1][0] + n1x * math.cos(a) * r + t1x * math.sin(a) * r,
                centers[-1][1] + n1y * math.cos(a) * r + t1y * math.sin(a) * r,
            ))

        ribbon = left_pts + cap_end + list(reversed(right_pts)) + cap_start
        try:
            res = pathops.simplify(polygon_to_path(ribbon), fix_winding=True, clockwise=False)
        except pathops.PathOpsError:
            res = polygon_to_path(ribbon)

    # Secondary faint side-lead graphite trace in `pencil` mode
    if style == "pencil" and not closed and n >= 7 and rng.random() < 0.45:
        i0 = rng.randint(0, n // 4)
        i1 = rng.randint((3 * n) // 4, n - 1)
        off = rng.choice([-1.0, 1.0]) * half_w * rng.uniform(0.60, 0.95)
        ghost_pts = [
            (centers[k][0] + off * 0.65, centers[k][1] + off * 0.45)
            for k in range(i0, i1 + 1)
        ]
        ghost = stroke_to_hand_path(
            ghost_pts,
            rng,
            style="micro",
            half_w=half_w * 0.34,
            wobble_scale=1.2,
            taper_ends=True,
        )
        res = safe_op(res, ghost, pathops.PathOp.UNION)

    return res


def strokes_to_merged_path(
    strokes: Sequence[Stroke],
    seed: int = 2027,
    style: str = "ink",
    half_w: float = 2.0,
    wobble_scale: float = 1.0,
    taper_ends: bool = False,
) -> pathops.Path:
    rng = random.Random(seed)
    parts = [
        stroke_to_hand_path(
            st,
            rng,
            style=style,
            half_w=half_w,
            wobble_scale=wobble_scale,
            taper_ends=taper_ends,
        )
        for st in strokes
    ]
    return union_paths(parts)


# ---------------------------------------------------------------------------
# 4. Compact SVG Path Serializer & High-DPI PNG Renderer
# ---------------------------------------------------------------------------

def rdp_simplify(pts: Sequence[Pt], eps: float = 0.25) -> Stroke:
    if len(pts) <= 3 or eps <= 0.0:
        return list(pts)
    x0, y0 = pts[0]
    x1, y1 = pts[-1]
    dx, dy = x1 - x0, y1 - y0
    denom = math.hypot(dx, dy)
    max_d = -1.0
    idx = 0
    for i in range(1, len(pts) - 1):
        px, py = pts[i]
        if denom < 1e-6:
            d = math.hypot(px - x0, py - y0)
        else:
            d = abs(dy * px - dx * py + x1 * y0 - y1 * x0) / denom
        if d > max_d:
            max_d = d
            idx = i
    if max_d > eps:
        left = rdp_simplify(pts[: idx + 1], eps)
        right = rdp_simplify(pts[idx:], eps)
        return left[:-1] + right
    return [pts[0], pts[-1]]


def path_to_svg_d(
    p: pathops.Path,
    tx: float = 0.0,
    ty: float = 0.0,
    scale: float = 1.0,
    flip_y: bool = False,
    pivot: Pt = (0.0, 0.0),
    rdp_eps: float = 0.14,
    precision: int = 2,
) -> str:
    if p is None or p.bounds is None:
        return ""
    px, py = pivot
    fmt = f"{{:.{precision}f}}"

    def xf(pt: Pt) -> Pt:
        dx = (pt[0] - px) * scale
        dy = (pt[1] - py) * (-scale if flip_y else scale)
        return (tx + dx, ty + dy)

    cmds: list[str] = []
    cur_poly: Stroke = []

    def flush_poly() -> None:
        nonlocal cur_poly
        if len(cur_poly) >= 3:
            simp = rdp_simplify(cur_poly, rdp_eps)
            if len(simp) >= 3:
                parts = [f"M{fmt.format(simp[0][0])},{fmt.format(simp[0][1])}"]
                parts.extend(f"L{fmt.format(pt[0])},{fmt.format(pt[1])}" for pt in simp[1:])
                parts.append("Z")
                cmds.append("".join(parts))
        cur_poly = []

    for verb, pts in p.segments:
        if verb == "moveTo":
            flush_poly()
            cur_poly = [xf(pts[0])]
        elif verb == "lineTo":
            cur_poly.append(xf(pts[0]))
        elif verb in ("qCurveTo", "curveTo"):
            for q in pts:
                if q is not None:
                    cur_poly.append(xf(q))
        elif verb == "close":
            flush_poly()
    flush_poly()
    return "".join(cmds)


def wrap_svg(
    inner_elements: Sequence[str],
    width: int | float,
    height: int | float,
    bg: str | None = None,
    bg_radius: float = 0.0,
) -> str:
    lines = [
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {width} {height}" width="{width}" height="{height}">'
    ]
    if bg:
        rx_attr = f' rx="{bg_radius}" ry="{bg_radius}"' if bg_radius > 0 else ""
        lines.append(f'  <rect x="0" y="0" width="{width}" height="{height}" fill="{bg}"{rx_attr}/>')
    for el in inner_elements:
        if el:
            lines.append(f"  {el}")
    lines.append("</svg>\n")
    return "\n".join(lines)


def render_svg_to_png(svg_text: str, out_png: Path, width: int | None = None, height: int | None = None) -> None:
    kwargs: dict[str, object] = {"svg_string": svg_text}
    if width is not None:
        kwargs["width"] = width
    if height is not None:
        kwargs["height"] = height
    png_bytes = resvg_py.svg_to_bytes(**kwargs)
    out_png.parent.mkdir(parents=True, exist_ok=True)
    out_png.write_bytes(png_bytes)


# ---------------------------------------------------------------------------
# 5. Hand-Drawn UI Component Primitive Generators
# ---------------------------------------------------------------------------

def make_wobbly_box_strokes(
    x: float,
    y: float,
    w: float,
    h: float,
    rng: random.Random,
    radius: float = 12.0,
    breathe: float = 1.6,
) -> list[Stroke]:
    """HEYTEA-style relaxed hand-drawn rounded card/tile frame.

    Drawn as two organic meeting brackets or single continuous slightly imperfect rounded loop
    with subtle corner character (never stiff geometric `<rect>`).
    """
    r = min(radius, w * 0.35, h * 0.35)
    j = lambda a=breathe: rng.uniform(-a, a)
    pts: Stroke = []
    # Start near top-left after corner, loop clockwise and slightly overlap start by 4..8px
    pts.extend(poly_pts([(x + r + j(1.0), y + j()), (x + w * 0.5 + j(), y + j()), (x + w - r + j(1.0), y + j())], step_len=14))
    pts.extend(quad_pts((x + w - r, y + j(0.8)), (x + w + j(1.0), y + j(1.0)), (x + w + j(0.8), y + r), steps=8))
    pts.extend(poly_pts([(x + w + j(0.8), y + r), (x + w + j(), y + h * 0.5 + j()), (x + w + j(0.8), y + h - r)], step_len=14))
    pts.extend(quad_pts((x + w + j(0.8), y + h - r), (x + w + j(1.0), y + h + j(1.0)), (x + w - r, y + h + j(0.8)), steps=8))
    pts.extend(poly_pts([(x + w - r, y + h + j(0.8)), (x + w * 0.5 + j(), y + h + j()), (x + r, y + h + j(0.8))], step_len=14))
    pts.extend(quad_pts((x + r, y + h + j(0.8)), (x + j(1.0), y + h + j(1.0)), (x + j(0.8), y + h - r), steps=8))
    pts.extend(poly_pts([(x + j(0.8), y + h - r), (x + j(), y + h * 0.5 + j()), (x + j(0.8), y + r)], step_len=14))
    pts.extend(quad_pts((x + j(0.8), y + r), (x + j(1.0), y + j(1.0)), (x + r + rng.uniform(1.5, 5.5), y + rng.uniform(-0.8, 1.4)), steps=8))
    return [chaikin_smooth(pts, iterations=1)]


def make_wobbly_capsule_strokes(
    x: float,
    y: float,
    w: float,
    h: float,
    rng: random.Random,
    breathe: float = 1.2,
) -> list[Stroke]:
    """Single-stroke hand-looped pill capsule (supports both horizontal w>=h and vertical h>w)."""
    pts: Stroke = []
    if h > w:
        r = w * 0.5
        cx = x + r
        cy_t = y + r
        cy_b = y + h - r
        pts.extend(arc_pts(cx, cy_t, r, r + rng.uniform(-breathe * 0.6, breathe * 0.8), 180, 360, steps=14))
        pts.extend(poly_pts([(x + w + rng.uniform(-breathe, breathe), cy_t), (x + w + rng.uniform(-breathe, breathe), cy_b)], step_len=12)[1:])
        pts.extend(arc_pts(cx, cy_b, r, r + rng.uniform(-breathe * 0.8, breathe * 0.6), 0, 180, steps=14)[1:])
        pts.extend(poly_pts([(x + rng.uniform(-breathe, breathe), cy_b), (x + rng.uniform(-breathe, breathe), cy_t - 1.5)], step_len=12)[1:])
        return [chaikin_smooth(pts, iterations=1)]
    r = h * 0.5
    cx_l = x + r
    cx_r = x + w - r
    cy = y + r
    pts.extend(poly_pts([(cx_l + 2.0, y + rng.uniform(-breathe, breathe)), (cx_r, y + rng.uniform(-breathe, breathe))], step_len=12))
    pts.extend(arc_pts(cx_r, cy, r + rng.uniform(-breathe * 0.6, breathe * 0.8), r, -90, 90, steps=14))
    pts.extend(poly_pts([(cx_r, y + h + rng.uniform(-breathe, breathe)), (cx_l, y + h + rng.uniform(-breathe, breathe))], step_len=12))
    pts.extend(arc_pts(cx_l, cy, r + rng.uniform(-breathe * 0.8, breathe * 0.6), r, 90, 276, steps=15))
    return [chaikin_smooth(pts, iterations=1)]


def make_wobbly_circle_strokes(
    cx: float,
    cy: float,
    r: float,
    rng: random.Random,
    overlap_deg: float = 14.0,
) -> list[Stroke]:
    """Hand-looped organic circle with subtle start/end ink overlap."""
    start_a = rng.uniform(-115, -65)
    rx = r * rng.uniform(0.97, 1.03)
    ry = r * rng.uniform(0.97, 1.03)
    pts = arc_pts(cx, cy, rx, ry, start_a, start_a + 360.0 + overlap_deg, steps=36, rot_deg=rng.uniform(-12, 12))
    return [pts]


def make_wobbly_line(p0: Pt, p1: Pt, rng: random.Random, bow: float = 1.6) -> Stroke:
    mx = (p0[0] + p1[0]) * 0.5 + rng.uniform(-bow, bow) * 0.4
    my = (p0[1] + p1[1]) * 0.5 + rng.uniform(-bow, bow)
    return chaikin_smooth([p0, (mx, my), p1], iterations=2)


def make_rough_fill_capsule_path(
    x: float,
    y: float,
    w: float,
    h: float,
    rng: random.Random,
    jitter: float = 1.4,
) -> pathops.Path:
    """Organic hand-filled capsule / wash shape (supports horizontal and vertical capsules)."""
    pts: Stroke = []
    if h > w:
        r = w * 0.5
        cx = x + r
        cy_t = y + r
        cy_b = max(cy_t, y + h - r)
        top_arc = arc_pts(cx, cy_t, r, r, 180, 360, steps=12)
        right_e = poly_pts([(x + w, cy_t), (x + w, cy_b)], step_len=14)
        bot_arc = arc_pts(cx, cy_b, r, r, 0, 180, steps=12)
        left_e = poly_pts([(x, cy_b), (x, cy_t)], step_len=14)
        raw = top_arc + right_e[1:] + bot_arc[1:] + left_e[1:-1]
    else:
        r = h * 0.5
        cx_l = x + r
        cx_r = max(cx_l, x + w - r)
        cy = y + r
        top = poly_pts([(cx_l, y), (cx_r, y)], step_len=14)
        right_arc = arc_pts(cx_r, cy, r, r, -90, 90, steps=12)
        bot = poly_pts([(cx_r, y + h), (cx_l, y + h)], step_len=14)
        left_arc = arc_pts(cx_l, cy, r, r, 90, 270, steps=12)
        raw = top + right_arc[1:] + bot[1:] + left_arc[1:-1]
    for i, (px, py) in enumerate(raw):
        ang = math.tau * i / max(1, len(raw))
        jx = math.sin(ang * 3.0 + rng.uniform(-0.3, 0.3)) * jitter * 0.7 + rng.uniform(-jitter * 0.4, jitter * 0.4)
        jy = math.cos(ang * 2.0 + rng.uniform(-0.3, 0.3)) * jitter * 0.7 + rng.uniform(-jitter * 0.4, jitter * 0.4)
        pts.append((px + jx, py + jy))
    return polygon_to_path(chaikin_smooth(pts, iterations=1, closed=True)[:-1])


def make_rough_wash_rect_path(
    x: float,
    y: float,
    w: float,
    h: float,
    rng: random.Random,
    radius: float = 10.0,
    jitter: float = 1.8,
) -> pathops.Path:
    """Off-register soft rounded block wash behind active cards or editorial highlights."""
    r = min(radius, w * 0.35, h * 0.35)
    raw: Stroke = []
    raw.extend(poly_pts([(x + r, y), (x + w - r, y)], step_len=18))
    raw.extend(arc_pts(x + w - r, y + r, r, r, -90, 0, steps=6)[1:])
    raw.extend(poly_pts([(x + w, y + r), (x + w, y + h - r)], step_len=18)[1:])
    raw.extend(arc_pts(x + w - r, y + h - r, r, r, 0, 90, steps=6)[1:])
    raw.extend(poly_pts([(x + w - r, y + h), (x + r, y + h)], step_len=18)[1:])
    raw.extend(arc_pts(x + r, y + h - r, r, r, 90, 180, steps=6)[1:])
    raw.extend(poly_pts([(x, y + h - r), (x, y + r)], step_len=18)[1:])
    raw.extend(arc_pts(x + r, y + r, r, r, 180, 270, steps=6)[1:-1])
    pts = [
        (px + rng.uniform(-jitter, jitter), py + rng.uniform(-jitter, jitter))
        for px, py in raw
    ]
    return polygon_to_path(chaikin_smooth(pts, iterations=1, closed=True)[:-1])
