#!/usr/bin/env python3
"""99 language-neutral, pure monochrome hand-drawn UI micro-icons (24x24 viewBox).

Covers 100% of:
- Shell, Navigation, Language Switcher (Globe / Translate), Search & Light/Dark Theme (14)
- All 37 official Bose `AudioModesPrompt` enum presets mapped to 26 distinct scene icons
- All 28 `ActionButtonMode` & `AudioControlSourceType` (BT, AUX, USB, LE Audio, Auracast) & BMAP controls
- Media Playback transport controls (6)
- Battery, Language-Neutral Left/Right Earbuds, Charging Case, Offline/Firmware-Lock Trust & Actions (25)
"""

from __future__ import annotations

import json
import math
import random
import sys
from pathlib import Path
from typing import Callable

HERE = Path(__file__).resolve().parent
if str(HERE) not in sys.path:
    sys.path.insert(0, str(HERE))

import pathops

from stroke_engine import (
    INK_BLACK,
    Stroke,
    arc_pts,
    chaikin_smooth,
    cubic_pts,
    dot_path,
    path_to_svg_d,
    poly_pts,
    polygon_to_path,
    safe_op,
    stroke_to_hand_path,
    union_paths,
    wrap_svg,
)

REPO_ROOT = HERE.parents[1]
ICONS_OUT_DIR = REPO_ROOT / "assets" / "handdrawn" / "icons"

IconBuilder = Callable[[random.Random], pathops.Path]

# Authoritative mapping from all 37 official `AudioModesPrompt` enum names (`enums.md` lines 90-131)
AUDIO_MODE_ICON_MAP: dict[str, str] = {
    "NONE": "mode-quiet",
    "QUIET": "mode-quiet",
    "AWARE": "mode-aware",
    "TRANSPARENT": "mode-aware",
    "TRANSPARENCY": "mode-aware",
    "MASKING": "mode-calm",
    "COMFORT": "mode-calm",
    "COMMUTE": "mode-commute",
    "OUTDOOR": "mode-outdoor",
    "WORKOUT": "mode-workout",
    "HOME": "mode-home",
    "WORK": "mode-work",
    "MUSIC": "mode-music",
    "FOCUS": "mode-focus",
    "RELAX": "mode-rest",
    "FLIGHT": "mode-flight",
    "AIRPORT": "mode-flight",
    "DRIVING": "mode-driving",
    "TRAINING": "mode-workout",
    "GYM": "mode-workout",
    "RUN": "mode-run",
    "WALK": "mode-walk",
    "HIKE": "mode-hike",
    "TALK": "mode-talk",
    "CALL": "mode-call",
    "WHISPER": "mode-talk",
    "HEARING": "mode-aware",
    "LEARN": "mode-learn",
    "PODCAST": "mode-podcast",
    "AUDIOBOOK": "mode-audiobook",
    "CALM": "mode-calm",
    "SLEEP": "mode-sleep",
    "MEDITATE": "mode-meditate",
    "YOGA": "mode-meditate",
    "IMMERSION": "mode-immersion",
    "STEREO": "mode-stereo",
    "CINEMA": "mode-cinema",
}

# Authoritative mapping from official `ActionButtonMode` enum (`enums.md` lines 19-51)
ACTION_BUTTON_ICON_MAP: dict[str, str] = {
    "NotConfigured": "ctrl-shortcut",
    "Vpa": "ctrl-voice-assistant",
    "Anr": "ctrl-anc",
    "BatteryLevel": "status-battery-full",
    "PlayPause": "media-play",
    "IncreaseCnc": "ctrl-anc-up",
    "DecreaseCnc": "ctrl-anc-down",
    "ToggleWuw": "ctrl-voice-assistant",
    "SwitchSourceDevice": "ctrl-multipoint",
    "ConversationMode": "ctrl-conversation",
    "TrackForward": "media-next",
    "TrackBack": "media-prev",
    "FetchNotifications": "ctrl-voice-prompt",
    "WindMode": "ctrl-wind",
    "Disabled": "nav-close",
    "SpotifyGoMode": "media-stream",
    "ModesCarousel": "mode-quiet",
    "VolumePresetCarousel": "ctrl-volume",
    "SpatialAudioMode": "mode-immersion",
    "LineInSwitch": "ctrl-source-aux",
    "Linking": "ctrl-source-broadcast",
    "Alexa": "ctrl-voice-assistant",
}


def _s(strokes: list[Stroke], rng: random.Random, hw: float = 0.86, wob: float = 0.90) -> pathops.Path:
    return union_paths(
        stroke_to_hand_path(st, rng, style="micro", half_w=hw, wobble_scale=wob)
        for st in strokes
    )


def _circle(cx: float, cy: float, r: float, overlap: float = 8.0) -> Stroke:
    return arc_pts(cx, cy, r, r, -95, 265 + overlap, steps=30)


def _box(x: float, y: float, w: float, h: float, r: float = 2.4) -> Stroke:
    r = min(r, w * 0.48, h * 0.48)
    pts: Stroke = []
    pts.extend(poly_pts([(x + r, y), (x + w - r, y)], step_len=3))
    pts.extend(arc_pts(x + w - r, y + r, r, r, -90, 0, steps=5)[1:])
    pts.extend(poly_pts([(x + w, y + r), (x + w, y + h - r)], step_len=3)[1:])
    pts.extend(arc_pts(x + w - r, y + h - r, r, r, 0, 90, steps=5)[1:])
    pts.extend(poly_pts([(x + w - r, y + h), (x + r, y + h)], step_len=3)[1:])
    pts.extend(arc_pts(x + r, y + h - r, r, r, 90, 180, steps=5)[1:])
    pts.extend(poly_pts([(x, y + h - r), (x, y + r)], step_len=3)[1:])
    pts.extend(arc_pts(x + r, y + r, r, r, 180, 275, steps=5)[1:])
    return pts


def _star_pts(cx: float, cy: float, r_out: float, r_in: float) -> Stroke:
    pts: Stroke = []
    for i in range(10):
        a = math.radians(-90 + i * 36)
        r = r_out if i % 2 == 0 else r_in
        pts.append((cx + r * math.cos(a), cy + r * math.sin(a)))
    pts.append(pts[0])
    return chaikin_smooth(pts, iterations=1)


def build_icon_registry() -> dict[str, tuple[str, IconBuilder]]:
    reg: dict[str, tuple[str, IconBuilder]] = {}

    # ================= 1. Navigation, Language, Search & Theme (14) =================
    reg["nav-devices"] = ("nav", lambda rng: _s([
        _box(2.2, 4.8, 8.0, 14.4, r=1.9), poly_pts([(5.2, 16.8), (7.2, 16.8)]),
        arc_pts(17.4, 11.4, 4.0, 4.6, 185, 355, steps=18),
        _box(12.6, 11.4, 2.2, 4.8, r=1.0), _box(20.0, 11.4, 2.2, 4.8, r=1.0),
    ], rng, hw=0.76))
    reg["nav-back"] = ("nav", lambda rng: _s([chaikin_smooth([(14.8, 5.2), (8.0, 12.0), (14.8, 18.8)], 1)], rng, hw=0.94))
    reg["nav-chevron-right"] = ("nav", lambda rng: _s([chaikin_smooth([(9.2, 5.5), (15.8, 12.0), (9.2, 18.5)], 1)], rng, hw=0.92))
    reg["nav-close"] = ("nav", lambda rng: _s([
        chaikin_smooth([(6.2, 6.2), (12.1, 11.9), (17.8, 17.8)], 1),
        chaikin_smooth([(17.8, 6.2), (11.9, 12.1), (6.2, 17.8)], 1),
    ], rng, hw=0.92))
    reg["nav-plus"] = ("nav", lambda rng: _s([
        chaikin_smooth([(12.0, 5.2), (11.9, 12.0), (12.1, 18.8)], 1),
        chaikin_smooth([(5.2, 12.0), (12.0, 11.9), (18.8, 12.1)], 1),
    ], rng, hw=0.94))
    reg["nav-minus"] = ("nav", lambda rng: _s([chaikin_smooth([(5.2, 12.0), (12.0, 11.9), (18.8, 12.1)], 1)], rng, hw=0.94))
    reg["nav-more"] = ("nav", lambda rng: union_paths([
        _s([_circle(12.0, 12.0, 8.6)], rng, hw=0.82),
        dot_path(8.2, 12.0, 1.15, 1.15, rng), dot_path(12.0, 12.0, 1.15, 1.15, rng), dot_path(15.8, 12.0, 1.15, 1.15, rng),
    ]))

    def _gear(rng: random.Random) -> pathops.Path:
        pts: Stroke = []
        for i in range(24):
            a = math.radians(i * 15.0)
            r = 8.8 if (i % 4 in (1, 2)) else 6.6
            pts.append((12.0 + r * math.cos(a), 12.0 + r * math.sin(a)))
        pts.append(pts[0])
        return _s([chaikin_smooth(pts, 1), _circle(12.0, 12.0, 2.8)], rng, hw=0.82)
    reg["nav-settings"] = ("nav", _gear)

    reg["nav-letter"] = ("nav", lambda rng: union_paths([
        _s([_box(3.2, 5.6, 17.6, 12.8, r=2.2), chaikin_smooth([(3.8, 6.4), (12.0, 13.0), (20.2, 6.4)], 1)], rng, hw=0.84),
        dot_path(12.0, 13.2, 1.4, 1.3, rng),
    ]))
    reg["nav-language"] = ("nav", lambda rng: _s([
        _circle(12.0, 12.0, 8.6),
        arc_pts(12.0, 12.0, 4.2, 8.5, 0, 360, steps=26),
        poly_pts([(3.6, 12.0), (20.4, 12.0)]),
        cubic_pts((5.2, 7.6), (10.0, 8.8), (14.0, 8.8), (18.8, 7.6)),
        cubic_pts((5.2, 16.4), (10.0, 15.2), (14.0, 15.2), (18.8, 16.4)),
    ], rng, hw=0.78))
    reg["nav-translate"] = ("nav", lambda rng: _s([
        # Crisp open top-left speech tile with 3-stroke '文' + bottom-right overlapping tile with 'A'
        _box(2.6, 2.8, 11.4, 10.6, r=2.2),
        poly_pts([(5.4, 6.2), (11.2, 6.2)]),
        poly_pts([(8.3, 4.4), (8.3, 6.2)]),
        poly_pts([(6.0, 11.2), (10.6, 6.4)]),
        poly_pts([(6.4, 7.2), (10.6, 11.2)]),
        chaikin_smooth([(14.2, 10.4), (21.2, 10.4), (21.2, 21.0), (10.4, 21.0), (10.4, 13.8)], 1),
        chaikin_smooth([(13.2, 19.0), (15.8, 12.6), (18.4, 19.0)], 1),
        poly_pts([(14.1, 17.0), (17.5, 17.0)]),
    ], rng, hw=0.72))
    reg["nav-search"] = ("nav", lambda rng: _s([
        _circle(10.6, 10.6, 6.4),
        poly_pts([(15.4, 15.4), (20.2, 20.2)]),
    ], rng, hw=0.88))
    reg["nav-theme-light"] = ("nav", lambda rng: _s([
        _circle(12.0, 12.0, 4.2),
        poly_pts([(12.0, 3.2), (12.0, 5.4)]), poly_pts([(12.0, 18.6), (12.0, 20.8)]),
        poly_pts([(3.2, 12.0), (5.4, 12.0)]), poly_pts([(18.6, 12.0), (20.8, 12.0)]),
        poly_pts([(5.8, 5.8), (7.4, 7.4)]), poly_pts([(16.6, 16.6), (18.2, 18.2)]),
        poly_pts([(18.2, 5.8), (16.6, 7.4)]), poly_pts([(7.4, 16.6), (5.8, 18.2)]),
    ], rng, hw=0.84))
    reg["nav-theme-dark"] = ("nav", lambda rng: union_paths([
        _s([arc_pts(12.6, 12.0, 7.8, 7.8, 42, 308, steps=28), cubic_pts((18.0, 6.8), (12.2, 8.2), (11.8, 15.8), (17.8, 17.4))], rng, hw=0.84),
        dot_path(18.6, 6.0, 1.1, 1.1, rng),
    ]))

    # ================= 2. Complete Official Bose AudioModesPrompt Icons (26) =================
    reg["mode-quiet"] = ("mode", lambda rng: _s([
        cubic_pts((3.8, 11.2), (7.6, 16.2), (16.4, 16.2), (20.2, 11.2)),
        poly_pts([(12.0, 15.2), (12.0, 18.2)]), poly_pts([(7.4, 14.2), (5.8, 16.8)]), poly_pts([(16.6, 14.2), (18.2, 16.8)]),
    ], rng, hw=0.88))
    reg["mode-aware"] = ("mode", lambda rng: _s([
        cubic_pts((6.2, 8.8), (6.0, 3.8), (13.6, 3.6), (13.8, 9.2)),
        cubic_pts((13.8, 9.2), (14.0, 13.4), (10.6, 14.4), (10.4, 17.2)),
        cubic_pts((10.4, 17.2), (10.2, 19.6), (6.8, 19.6), (6.4, 17.4)),
        arc_pts(9.8, 9.4, 2.0, 2.4, -70, 130, steps=12),
        arc_pts(15.2, 12.0, 3.4, 4.8, -52, 52, steps=14), arc_pts(17.2, 12.0, 4.8, 7.2, -46, 46, steps=16),
    ], rng, hw=0.82))
    reg["mode-immersion"] = ("mode", lambda rng: union_paths([
        _s([arc_pts(12.0, 11.4, 3.4, 3.4, 180, 360, steps=14), _circle(12.0, 12.2, 2.2), arc_pts(12.0, 13.0, 9.4, 4.2, -32, 212, steps=26, rot_deg=-12)], rng, hw=0.82),
        dot_path(19.8, 10.2, 1.2, 1.2, rng), dot_path(4.2, 15.2, 1.1, 1.1, rng),
    ]))
    reg["mode-stereo"] = ("mode", lambda rng: union_paths([
        dot_path(12.0, 12.0, 1.8, 1.8, rng),
        _s([
            # Left & Right balanced stereo wave arcs flanking the listener center
            arc_pts(10.6, 12.0, 4.2, 5.2, 126, 234, steps=14),
            arc_pts(9.6, 12.0, 6.8, 8.2, 132, 228, steps=16),
            arc_pts(13.4, 12.0, 4.2, 5.2, -54, 54, steps=14),
            arc_pts(14.4, 12.0, 6.8, 8.2, -48, 48, steps=16),
        ], rng, hw=0.82),
    ]))
    reg["mode-cinema"] = ("mode", lambda rng: _s([
        _box(3.2, 5.2, 17.6, 13.6, r=2.0), poly_pts([(7.2, 5.4), (7.2, 18.6)]), poly_pts([(16.8, 5.4), (16.8, 18.6)]),
        poly_pts([(3.4, 9.8), (7.0, 9.8)]), poly_pts([(3.4, 14.2), (7.0, 14.2)]),
        poly_pts([(17.0, 9.8), (20.6, 9.8)]), poly_pts([(17.0, 14.2), (20.6, 14.2)]),
    ], rng, hw=0.78))
    reg["mode-commute"] = ("mode", lambda rng: union_paths([
        _s([_box(5.2, 3.6, 13.6, 13.6, r=3.0), poly_pts([(5.5, 11.2), (18.5, 11.2)]), poly_pts([(8.2, 17.4), (5.8, 20.6)]), poly_pts([(15.8, 17.4), (18.2, 20.6)])], rng, hw=0.84),
        dot_path(8.6, 14.2, 1.1, 1.1, rng), dot_path(15.4, 14.2, 1.1, 1.1, rng),
    ]))
    reg["mode-flight"] = ("mode", lambda rng: _s([
        chaikin_smooth([(12.0, 3.4), (13.6, 5.2), (13.6, 9.6), (20.6, 13.4), (20.6, 15.2), (13.6, 13.2), (13.6, 17.4), (16.4, 19.4), (16.4, 20.6), (12.0, 19.4), (7.6, 20.6), (7.6, 19.4), (10.4, 17.4), (10.4, 13.2), (3.4, 15.2), (3.4, 13.4), (10.4, 9.6), (10.4, 5.2), (12.0, 3.4)], 1),
    ], rng, hw=0.78))
    reg["mode-driving"] = ("mode", lambda rng: _s([
        _circle(12.0, 12.0, 8.6), _circle(12.0, 12.0, 2.4),
        poly_pts([(4.0, 10.6), (9.6, 11.4)]), poly_pts([(20.0, 10.6), (14.4, 11.4)]), poly_pts([(12.0, 14.4), (12.0, 20.4)]),
    ], rng, hw=0.82))
    reg["mode-focus"] = ("mode", lambda rng: union_paths([
        _s([_circle(12.0, 12.0, 8.2), _circle(12.0, 12.0, 4.4)], rng, hw=0.84),
        dot_path(12.0, 12.0, 1.4, 1.4, rng),
    ]))
    reg["mode-home"] = ("mode", lambda rng: _s([
        chaikin_smooth([(3.4, 11.2), (12.0, 4.0), (20.6, 11.2)], 1),
        chaikin_smooth([(5.8, 9.8), (5.8, 19.4), (18.2, 19.4), (18.2, 9.8)], 1),
        chaikin_smooth([(10.0, 19.2), (10.0, 13.8), (14.0, 13.8), (14.0, 19.2)], 1),
    ], rng, hw=0.85))
    reg["mode-work"] = ("mode", lambda rng: _s([
        _box(4.4, 9.6, 11.6, 9.6, r=2.4), arc_pts(16.0, 14.2, 3.2, 2.8, -85, 85, steps=14),
        cubic_pts((8.0, 7.4), (7.2, 5.6), (9.0, 5.0), (8.2, 3.4)), cubic_pts((12.2, 7.4), (11.4, 5.6), (13.2, 5.0), (12.4, 3.4)),
    ], rng, hw=0.84))
    reg["mode-music"] = ("mode", lambda rng: _s([
        poly_pts([(9.2, 16.8), (9.2, 6.2), (18.6, 4.4), (18.6, 15.0)]), poly_pts([(9.2, 9.4), (18.6, 7.6)]),
        _circle(6.8, 17.0, 2.3), _circle(16.2, 15.2, 2.3),
    ], rng, hw=0.84))
    reg["mode-podcast"] = ("mode", lambda rng: _s([
        _box(9.6, 4.2, 4.8, 8.8, r=2.4),
        arc_pts(12.0, 10.6, 5.0, 5.0, 0, 180, steps=16),
        poly_pts([(12.0, 15.6), (12.0, 20.2)]), poly_pts([(8.8, 20.2), (15.2, 20.2)]),
        arc_pts(12.0, 8.8, 8.2, 6.6, 146, 214, steps=12),
        arc_pts(12.0, 8.8, 8.2, 6.6, -34, 34, steps=12),
    ], rng, hw=0.78))
    reg["mode-audiobook"] = ("mode", lambda rng: _s([
        chaikin_smooth([(3.4, 6.2), (12.0, 7.8), (12.0, 19.2), (3.4, 17.6), (3.4, 6.2)], 1),
        chaikin_smooth([(20.6, 6.2), (12.0, 7.8), (12.0, 19.2), (20.6, 17.6), (20.6, 6.2)], 1),
        arc_pts(12.0, 5.4, 3.6, 2.2, 195, 345, steps=12),
    ], rng, hw=0.80))
    reg["mode-learn"] = ("mode", lambda rng: _s([
        chaikin_smooth([(6.2, 3.8), (17.8, 3.8), (17.8, 20.4), (12.0, 16.2), (6.2, 20.4), (6.2, 3.8)], 1),
        poly_pts([(9.2, 8.2), (14.8, 8.2)]),
    ], rng, hw=0.84))
    reg["mode-outdoor"] = ("mode", lambda rng: _s([
        cubic_pts((5.2, 18.8), (4.8, 9.2), (11.6, 4.2), (19.4, 4.6)),
        cubic_pts((19.4, 4.6), (19.0, 12.8), (14.2, 18.8), (5.2, 18.8)),
        cubic_pts((4.2, 19.8), (9.6, 14.4), (13.8, 10.2), (17.2, 6.8)),
    ], rng, hw=0.84))
    reg["mode-walk"] = ("mode", lambda rng: union_paths([
        dot_path(12.4, 4.8, 1.7, 1.7, rng),
        _s([
            # Calm upright walking figure (distinct from leaning sprinting mode-run)
            poly_pts([(12.2, 7.2), (11.8, 13.6)]),
            chaikin_smooth([(8.8, 11.6), (12.0, 8.2), (15.4, 11.4)], 1),
            chaikin_smooth([(11.8, 13.6), (8.8, 20.0)], 1),
            chaikin_smooth([(11.8, 13.6), (15.0, 20.0)], 1),
        ], rng, hw=0.84),
    ]))
    reg["mode-hike"] = ("mode", lambda rng: _s([
        chaikin_smooth([(2.4, 19.0), (9.6, 5.2), (16.4, 19.0)], 1),
        chaikin_smooth([(13.0, 19.0), (17.4, 9.6), (21.6, 19.0)], 1),
        poly_pts([(2.2, 19.0), (21.8, 19.0)]),
        chaikin_smooth([(7.2, 9.8), (9.6, 11.2), (11.8, 9.6)], 1),
    ], rng, hw=0.80))
    reg["mode-run"] = ("mode", lambda rng: union_paths([
        dot_path(15.2, 5.0, 1.7, 1.7, rng),
        _s([
            chaikin_smooth([(9.6, 8.8), (13.6, 8.2), (16.8, 10.8), (19.2, 10.2)], 1),
            chaikin_smooth([(13.4, 8.4), (11.2, 13.6), (15.4, 15.8), (16.6, 20.0)], 1),
            chaikin_smooth([(11.2, 13.6), (7.6, 15.6), (4.8, 15.0)], 1), poly_pts([(4.0, 11.2), (7.4, 11.2)]),
        ], rng, hw=0.84),
    ]))
    reg["mode-workout"] = ("mode", lambda rng: _s([
        _box(3.2, 8.2, 2.8, 7.6, r=1.0), _box(6.0, 6.2, 2.8, 11.6, r=1.0),
        poly_pts([(8.8, 12.0), (15.2, 12.0)]),
        _box(15.2, 6.2, 2.8, 11.6, r=1.0), _box(18.0, 8.2, 2.8, 7.6, r=1.0),
    ], rng, hw=0.80))
    reg["mode-rest"] = ("mode", lambda rng: _s([
        arc_pts(12.6, 12.0, 7.8, 7.8, 42, 308, steps=28),
        cubic_pts((18.0, 6.8), (12.2, 8.2), (11.8, 15.8), (17.8, 17.4)),
    ], rng, hw=0.84))
    reg["mode-sleep"] = ("mode", lambda rng: _s([
        arc_pts(10.8, 13.4, 6.6, 6.6, 46, 304, steps=24),
        cubic_pts((15.4, 9.0), (10.4, 10.2), (10.0, 16.6), (15.2, 18.0)),
        poly_pts([(15.4, 4.4), (19.8, 4.4), (15.4, 8.4), (19.8, 8.4)]),
    ], rng, hw=0.80))
    reg["mode-calm"] = ("mode", lambda rng: _s([
        cubic_pts((4.6, 8.2), (8.2, 6.2), (11.8, 10.2), (15.4, 8.2))
        + cubic_pts((15.4, 8.2), (17.2, 7.2), (18.4, 7.4), (19.4, 8.2))[1:],
        cubic_pts((3.4, 12.6), (7.6, 10.4), (12.4, 14.8), (16.6, 12.6))
        + cubic_pts((16.6, 12.6), (18.4, 11.6), (19.6, 11.8), (20.6, 12.6))[1:],
        cubic_pts((5.2, 17.0), (8.8, 15.0), (12.6, 18.8), (16.2, 17.0))
        + cubic_pts((16.2, 17.0), (17.6, 16.2), (18.4, 16.4), (19.0, 17.0))[1:],
    ], rng, hw=0.82))
    reg["mode-meditate"] = ("mode", lambda rng: _s([
        arc_pts(12.0, 6.2, 2.8, 2.0, 0, 360, steps=18),
        arc_pts(12.0, 11.0, 5.2, 2.6, 0, 360, steps=22),
        arc_pts(12.0, 16.8, 8.0, 3.2, 0, 360, steps=26),
    ], rng, hw=0.82))
    reg["mode-talk"] = ("mode", lambda rng: _s([
        chaikin_smooth([(3.4, 5.4), (14.8, 5.4), (14.8, 13.2), (8.6, 13.2), (5.2, 16.2), (5.4, 13.2), (3.4, 13.2), (3.4, 5.4)], 1),
        chaikin_smooth([(15.0, 9.6), (20.6, 9.6), (20.6, 16.8), (18.6, 16.8), (18.8, 19.6), (15.6, 16.8), (10.6, 16.8), (10.6, 13.6)], 1),
    ], rng, hw=0.78))
    reg["mode-call"] = ("mode", lambda rng: _s([
        chaikin_smooth([
            (6.4, 4.4), (9.4, 4.4), (10.8, 8.2), (8.8, 10.2),
            (10.6, 13.4), (13.8, 15.2), (15.8, 13.2), (19.6, 14.6),
            (19.6, 17.6), (17.2, 19.8), (11.6, 18.4), (5.6, 12.4), (4.2, 6.8), (6.4, 4.4),
        ], 1),
    ], rng, hw=0.82))

    # ================= 3. Acoustic, BMAP, Source & Shortcut Controls (28) =================
    reg["ctrl-anc"] = ("ctrl", lambda rng: _s([
        cubic_pts((2.8, 12.0), (4.4, 6.2), (6.2, 17.8), (7.8, 12.0)),
        cubic_pts((7.8, 12.0), (9.2, 7.6), (10.6, 16.4), (11.8, 12.0)),
        poly_pts([(13.2, 4.8), (13.2, 19.2)]), poly_pts([(15.4, 12.0), (21.0, 12.0)]),
    ], rng, hw=0.86))
    reg["ctrl-anc-up"] = ("ctrl", lambda rng: _s([
        cubic_pts((3.0, 13.6), (5.0, 8.0), (7.0, 19.2), (9.0, 13.6)),
        poly_pts([(11.2, 6.8), (11.2, 19.2)]),
        poly_pts([(17.2, 6.2), (17.2, 13.8)]), poly_pts([(13.4, 10.0), (21.0, 10.0)]),
    ], rng, hw=0.84))
    reg["ctrl-anc-down"] = ("ctrl", lambda rng: _s([
        cubic_pts((3.0, 13.6), (5.0, 8.0), (7.0, 19.2), (9.0, 13.6)),
        poly_pts([(11.4, 6.4), (11.4, 19.2)]),
        poly_pts([(14.8, 12.6), (20.8, 12.6)]),
    ], rng, hw=0.84))
    reg["ctrl-wind"] = ("ctrl", lambda rng: _s([
        cubic_pts((3.2, 9.2), (9.0, 9.2), (14.4, 9.2), (16.2, 7.0)), arc_pts(15.2, 7.0, 2.0, 2.0, -140, 85, steps=14),
        cubic_pts((3.2, 13.6), (11.0, 13.6), (17.2, 13.6), (18.8, 15.8)), arc_pts(17.6, 16.0, 2.2, 2.2, -85, 145, steps=14),
        poly_pts([(5.2, 19.4), (18.8, 4.6)]),
    ], rng, hw=0.84))
    reg["ctrl-conversation"] = ("ctrl", lambda rng: union_paths([
        dot_path(6.8, 7.2, 2.2, 2.2, rng), dot_path(17.2, 7.2, 2.2, 2.2, rng),
        _s([
            arc_pts(6.8, 17.6, 4.0, 5.2, 185, 355, steps=14),
            arc_pts(17.2, 17.6, 4.0, 5.2, 185, 355, steps=14),
            cubic_pts((9.8, 10.6), (11.4, 8.8), (12.6, 12.4), (14.2, 10.6)),
        ], rng, hw=0.82),
    ]))
    reg["ctrl-eq"] = ("ctrl", lambda rng: _s([
        poly_pts([(6.2, 4.2), (6.2, 8.2)]), poly_pts([(6.2, 13.4), (6.2, 19.8)]),
        poly_pts([(12.0, 4.2), (12.0, 12.4)]), poly_pts([(12.0, 17.6), (12.0, 19.8)]),
        poly_pts([(17.8, 4.2), (17.8, 6.4)]), poly_pts([(17.8, 11.6), (17.8, 19.8)]),
        _circle(6.2, 10.8, 2.2), _circle(12.0, 15.0, 2.2), _circle(17.8, 9.0, 2.2),
    ], rng, hw=0.82))
    reg["ctrl-volume"] = ("ctrl", lambda rng: _s([
        chaikin_smooth([(3.6, 9.6), (7.2, 9.6), (11.8, 5.6), (11.8, 18.4), (7.2, 14.4), (3.6, 14.4), (3.6, 9.6)], 1),
        arc_pts(13.2, 12.0, 3.4, 4.2, -52, 52, steps=14), arc_pts(14.4, 12.0, 5.8, 7.2, -48, 48, steps=16),
    ], rng, hw=0.84))
    reg["ctrl-volume-low"] = ("ctrl", lambda rng: _s([
        chaikin_smooth([(4.6, 9.6), (8.2, 9.6), (12.8, 5.6), (12.8, 18.4), (8.2, 14.4), (4.6, 14.4), (4.6, 9.6)], 1),
        arc_pts(14.4, 12.0, 3.6, 4.4, -52, 52, steps=14),
    ], rng, hw=0.84))
    reg["ctrl-mute"] = ("ctrl", lambda rng: _s([
        chaikin_smooth([(3.6, 9.6), (7.2, 9.6), (11.8, 5.6), (11.8, 18.4), (7.2, 14.4), (3.6, 14.4), (3.6, 9.6)], 1),
        poly_pts([(15.2, 9.2), (20.4, 14.8)]), poly_pts([(20.4, 9.2), (15.2, 14.8)]),
    ], rng, hw=0.84))
    reg["ctrl-multipoint"] = ("ctrl", lambda rng: _s([
        _box(2.8, 5.2, 10.6, 7.8, r=1.5), poly_pts([(1.8, 13.4), (14.4, 13.4)]),
        _box(14.2, 9.2, 6.8, 10.4, r=1.6), arc_pts(11.4, 17.6, 3.6, 2.8, 115, 255, steps=12),
    ], rng, hw=0.80))
    reg["ctrl-source-bt"] = ("ctrl", lambda rng: _s([
        poly_pts([(11.6, 3.6), (11.6, 20.4)]),
        chaikin_smooth([(6.8, 7.8), (17.0, 16.0), (11.6, 20.4)], 1),
        chaikin_smooth([(11.6, 3.6), (17.0, 8.0), (6.8, 16.2)], 1),
    ], rng, hw=0.82))
    reg["ctrl-source-aux"] = ("ctrl", lambda rng: _s([
        # Angled 3.5mm TRS audio jack plug + cord
        poly_pts([(18.8, 5.2), (14.6, 9.4)]),
        poly_pts([(16.2, 6.2), (17.8, 7.8)]),
        chaikin_smooth([(13.0, 7.8), (16.2, 11.0), (11.6, 15.6), (8.4, 12.4), (13.0, 7.8)], 1),
        cubic_pts((10.0, 14.0), (6.4, 17.6), (5.2, 19.6), (8.6, 20.2)),
    ], rng, hw=0.82))
    reg["ctrl-source-usb"] = ("ctrl", lambda rng: union_paths([
        _s([
            poly_pts([(12.0, 4.4), (12.0, 18.8)]),
            chaikin_smooth([(9.8, 6.8), (12.0, 4.0), (14.2, 6.8)], 1),
            chaikin_smooth([(12.0, 15.0), (7.2, 12.2), (7.2, 9.4)], 1),
            chaikin_smooth([(12.0, 13.4), (16.8, 10.6), (16.8, 8.2)], 1),
        ], rng, hw=0.80),
        dot_path(12.0, 19.4, 1.7, 1.7, rng),
        dot_path(7.2, 8.8, 1.3, 1.3, rng),
        dot_path(16.8, 7.6, 1.3, 1.3, rng),
    ]))
    reg["ctrl-source-le-audio"] = ("ctrl", lambda rng: _s([
        cubic_pts((3.4, 12.0), (3.4, 6.2), (9.6, 6.2), (12.0, 12.0)),
        cubic_pts((12.0, 12.0), (14.4, 17.8), (20.6, 17.8), (20.6, 12.0)),
        cubic_pts((20.6, 12.0), (20.6, 6.2), (14.4, 6.2), (12.0, 12.0)),
        cubic_pts((12.0, 12.0), (9.6, 17.8), (3.4, 17.8), (3.4, 12.0)),
    ], rng, hw=0.84))
    reg["ctrl-source-broadcast"] = ("ctrl", lambda rng: union_paths([
        dot_path(12.0, 10.4, 1.7, 1.7, rng),
        _s([
            poly_pts([(12.0, 12.2), (9.2, 20.2)]), poly_pts([(12.0, 12.2), (14.8, 20.2)]),
            arc_pts(12.0, 10.4, 4.8, 4.8, 135, 225, steps=12), arc_pts(12.0, 10.4, 4.8, 4.8, -45, 45, steps=12),
            arc_pts(12.0, 10.4, 8.0, 8.0, 140, 220, steps=14), arc_pts(12.0, 10.4, 8.0, 8.0, -40, 40, steps=14),
        ], rng, hw=0.80),
    ]))
    reg["ctrl-shortcut"] = ("ctrl", lambda rng: union_paths([
        _s([_box(6.0, 3.8, 5.6, 16.4, r=2.8), arc_pts(15.6, 11.4, 3.4, 3.4, -140, 60, steps=14), chaikin_smooth([(15.6, 11.4), (15.6, 19.6)], 1)], rng, hw=0.84),
        dot_path(8.8, 9.2, 1.2, 1.2, rng),
    ]))
    reg["ctrl-touch"] = ("ctrl", lambda rng: _s([
        arc_pts(12.0, 9.2, 3.2, 3.2, 155, 385, steps=16), arc_pts(12.0, 9.2, 6.2, 6.2, 190, 350, steps=16),
        chaikin_smooth([(10.2, 20.2), (10.2, 10.0), (12.0, 8.6), (13.8, 10.0), (13.8, 16.2), (17.2, 16.8), (17.2, 20.2)], 1),
    ], rng, hw=0.82))
    reg["ctrl-gesture-swipe"] = ("ctrl", lambda rng: _s([
        poly_pts([(4.6, 8.0), (19.4, 8.0)]),
        chaikin_smooth([(7.6, 5.4), (4.4, 8.0), (7.6, 10.6)], 1),
        chaikin_smooth([(16.4, 5.4), (19.6, 8.0), (16.4, 10.6)], 1),
        chaikin_smooth([(10.4, 20.4), (10.4, 13.0), (12.2, 11.6), (14.0, 13.0), (14.0, 20.4)], 1),
    ], rng, hw=0.80))
    reg["ctrl-gesture-tap"] = ("ctrl", lambda rng: union_paths([
        _s([
            _circle(12.0, 8.8, 4.6),
            chaikin_smooth([(10.2, 20.4), (10.2, 11.6), (12.0, 10.2), (13.8, 11.6), (13.8, 20.4)], 1),
        ], rng, hw=0.82),
        dot_path(12.0, 8.8, 1.3, 1.3, rng),
    ]))
    reg["ctrl-self-voice"] = ("ctrl", lambda rng: _s([
        cubic_pts((9.2, 4.6), (6.6, 6.2), (6.2, 9.2), (4.2, 11.4)),
        chaikin_smooth([(4.2, 11.4), (6.2, 12.2), (6.2, 16.4), (9.8, 18.4)], 1),
        arc_pts(13.4, 12.6, 6.0, 6.0, -70, 105, steps=18), arc_pts(13.0, 12.6, 3.2, 3.2, -55, 75, steps=12),
    ], rng, hw=0.84))
    reg["ctrl-head-detect"] = ("ctrl", lambda rng: _s([
        arc_pts(12.0, 12.6, 6.8, 7.4, 180, 360, steps=20),
        _box(3.8, 11.8, 2.6, 5.4, r=1.2), _box(17.6, 11.8, 2.6, 5.4, r=1.2),
        poly_pts([(12.0, 8.2), (12.0, 11.8)]), poly_pts([(10.2, 10.0), (13.8, 10.0)]),
    ], rng, hw=0.82))
    reg["ctrl-ear-fit"] = ("ctrl", lambda rng: _s([
        # Ear contour + inner tragus curve + snug acoustic fit checkmark
        cubic_pts((5.2, 8.8), (5.0, 3.6), (13.0, 3.4), (13.2, 9.2)),
        cubic_pts((13.2, 9.2), (13.4, 13.4), (9.8, 14.6), (9.6, 17.4)),
        cubic_pts((9.6, 17.4), (9.4, 19.8), (6.0, 19.8), (5.4, 17.6)),
        arc_pts(8.8, 9.4, 1.9, 2.3, -70, 130, steps=12),
        chaikin_smooth([(13.8, 14.8), (16.4, 17.6), (21.0, 11.8)], 1),
    ], rng, hw=0.82))
    reg["ctrl-voice-prompt"] = ("ctrl", lambda rng: _s([
        chaikin_smooth([(4.2, 6.4), (19.8, 6.4), (19.8, 15.8), (11.8, 15.8), (7.4, 19.4), (7.8, 15.8), (4.2, 15.8), (4.2, 6.4)], 1),
        poly_pts([(8.0, 9.8), (16.0, 9.8)]), poly_pts([(8.0, 12.8), (13.4, 12.8)]),
    ], rng, hw=0.84))
    reg["ctrl-voice-assistant"] = ("ctrl", lambda rng: _s([
        poly_pts([(4.4, 10.4), (4.4, 15.6)]),
        poly_pts([(8.2, 6.8), (8.2, 19.2)]),
        poly_pts([(12.0, 9.2), (12.0, 16.8)]),
        poly_pts([(15.8, 11.2), (15.8, 14.8)]),
        chaikin_smooth([
            (18.2, 3.4), (19.0, 5.8), (21.4, 6.6), (19.0, 7.4),
            (18.2, 9.8), (17.4, 7.4), (15.0, 6.6), (17.4, 5.8), (18.2, 3.4),
        ], 1),
    ], rng, hw=0.82))
    reg["ctrl-timer"] = ("ctrl", lambda rng: _s([
        _circle(12.0, 13.0, 7.4), poly_pts([(9.6, 3.4), (14.4, 3.4)]), poly_pts([(12.0, 3.4), (12.0, 5.4)]),
        chaikin_smooth([(12.0, 9.0), (12.0, 13.2), (15.2, 14.8)], 1),
    ], rng, hw=0.84))
    reg["ctrl-find-chirp"] = ("ctrl", lambda rng: _s([
        _circle(8.4, 12.6, 3.4), chaikin_smooth([(7.0, 15.6), (6.2, 20.0), (8.6, 20.0), (9.4, 15.8)], 1),
        arc_pts(12.6, 11.6, 3.8, 4.6, -55, 55, steps=14), arc_pts(14.2, 11.6, 6.4, 7.6, -50, 50, steps=16),
    ], rng, hw=0.84))
    reg["ctrl-calibrate"] = ("ctrl", lambda rng: union_paths([
        _s([
            _circle(12.0, 12.0, 4.2),
            chaikin_smooth([(4.2, 8.2), (4.2, 4.2), (8.2, 4.2)], 1), chaikin_smooth([(15.8, 4.2), (19.8, 4.2), (19.8, 8.2)], 1),
            chaikin_smooth([(19.8, 15.8), (19.8, 19.8), (15.8, 19.8)], 1), chaikin_smooth([(8.2, 19.8), (4.2, 19.8), (4.2, 15.8)], 1),
        ], rng, hw=0.82),
        dot_path(12.0, 12.0, 1.2, 1.2, rng),
    ]))
    reg["ctrl-power"] = ("ctrl", lambda rng: _s([
        poly_pts([(12.0, 3.4), (12.0, 11.6)]),
        arc_pts(12.0, 12.8, 7.4, 7.4, -52, 232, steps=26),
    ], rng, hw=0.88))

    # ================= 4. Media Transport & Streaming (6) =================
    reg["media-play"] = ("media", lambda rng: _s([
        chaikin_smooth([(7.2, 5.2), (18.6, 12.0), (7.2, 18.8), (7.2, 5.2)], 1),
    ], rng, hw=0.88))
    reg["media-pause"] = ("media", lambda rng: _s([
        _box(6.4, 5.4, 3.6, 13.2, r=1.4), _box(14.0, 5.4, 3.6, 13.2, r=1.4),
    ], rng, hw=0.84))
    reg["media-stop"] = ("media", lambda rng: _s([_box(6.2, 6.2, 11.6, 11.6, r=2.0)], rng, hw=0.86))
    reg["media-prev"] = ("media", lambda rng: _s([
        poly_pts([(6.2, 6.0), (6.2, 18.0)]),
        chaikin_smooth([(17.8, 6.0), (9.4, 12.0), (17.8, 18.0), (17.8, 6.0)], 1),
    ], rng, hw=0.84))
    reg["media-next"] = ("media", lambda rng: _s([
        poly_pts([(17.8, 6.0), (17.8, 18.0)]),
        chaikin_smooth([(6.2, 6.0), (14.6, 12.0), (6.2, 18.0), (6.2, 6.0)], 1),
    ], rng, hw=0.84))
    reg["media-stream"] = ("media", lambda rng: _s([
        _circle(12.0, 12.0, 8.6),
        cubic_pts((7.6, 9.8), (11.2, 8.6), (14.4, 9.0), (16.8, 10.6)),
        cubic_pts((8.2, 12.6), (11.2, 11.6), (13.8, 12.0), (15.8, 13.2)),
        cubic_pts((9.0, 15.2), (11.2, 14.6), (13.2, 14.8), (14.8, 15.8)),
    ], rng, hw=0.80))

    # ================= 5. Status, Battery, Language-Neutral Earbuds, Trust & Actions (25) =================
    def _bat_shell(bars: int, rng: random.Random) -> pathops.Path:
        strokes = [_box(2.8, 7.2, 16.2, 9.6, r=2.0), poly_pts([(21.0, 10.0), (21.0, 14.0)])]
        for b in range(bars):
            bx = 6.2 + b * 4.2
            strokes.append(poly_pts([(bx, 9.8), (bx, 14.2)]))
        return _s(strokes, rng, hw=0.84)

    reg["status-battery-full"] = ("status", lambda rng: _bat_shell(3, rng))
    reg["status-battery-mid"] = ("status", lambda rng: _bat_shell(2, rng))
    reg["status-battery-low"] = ("status", lambda rng: _bat_shell(1, rng))
    reg["status-battery-empty"] = ("status", lambda rng: _bat_shell(0, rng))
    reg["status-charging"] = ("status", lambda rng: _s([
        chaikin_smooth([(13.4, 3.6), (6.8, 12.8), (12.4, 12.8), (10.6, 20.4), (17.2, 11.2), (11.6, 11.2), (13.4, 3.6)], 1),
    ], rng, hw=0.84))

    # Language-neutral anatomical left / right earbuds (single-contour ergonomic chamber + stem + silicone tip)
    reg["status-earbud-left"] = ("status", lambda rng: _s([
        chaikin_smooth([
            (13.6, 5.4), (17.4, 5.8), (18.2, 9.6), (17.4, 19.6),
            (14.0, 19.6), (13.6, 13.0), (10.2, 12.2), (9.8, 8.2), (13.6, 5.4),
        ], 1),
        arc_pts(8.4, 10.0, 2.2, 2.8, 75, 285, steps=12),
    ], rng, hw=0.80))
    reg["status-earbud-right"] = ("status", lambda rng: _s([
        chaikin_smooth([
            (10.4, 5.4), (6.6, 5.8), (5.8, 9.6), (6.6, 19.6),
            (10.0, 19.6), (10.4, 13.0), (13.8, 12.2), (14.2, 8.2), (10.4, 5.4),
        ], 1),
        arc_pts(15.6, 10.0, 2.2, 2.8, -105, 105, steps=12),
    ], rng, hw=0.80))
    reg["status-earbud-l"] = ("status", lambda rng: _s([_circle(12.0, 12.0, 8.6), chaikin_smooth([(9.6, 8.0), (9.6, 15.8), (14.8, 15.8)], 1)], rng, hw=0.84))
    reg["status-earbud-r"] = ("status", lambda rng: _s([
        _circle(12.0, 12.0, 8.6), poly_pts([(9.4, 16.0), (9.4, 8.0)]),
        cubic_pts((9.4, 8.0), (15.2, 7.8), (15.2, 12.4), (9.4, 12.2)), poly_pts([(12.2, 12.2), (15.0, 16.0)]),
    ], rng, hw=0.80))
    reg["status-case"] = ("status", lambda rng: union_paths([
        _s([_box(4.0, 6.4, 16.0, 12.2, r=4.2), poly_pts([(4.4, 11.6), (19.6, 11.6)])], rng, hw=0.84),
        dot_path(12.0, 14.8, 1.2, 1.2, rng),
    ]))
    reg["status-bt"] = ("status", lambda rng: _s([
        poly_pts([(11.6, 3.4), (11.6, 20.6)]),
        chaikin_smooth([(6.6, 7.6), (17.2, 16.2), (11.6, 20.6)], 1),
        chaikin_smooth([(11.6, 3.4), (17.2, 7.8), (6.6, 16.4)], 1),
    ], rng, hw=0.82))
    reg["status-bt-off"] = ("status", lambda rng: _s([
        poly_pts([(11.6, 3.6), (11.6, 20.4)]),
        chaikin_smooth([(7.2, 8.0), (16.8, 16.0), (11.6, 20.4)], 1),
        chaikin_smooth([(11.6, 3.6), (16.8, 8.0)], 1),
        poly_pts([(4.4, 19.6), (19.6, 4.4)]),
    ], rng, hw=0.80))
    reg["status-offline-shield"] = ("status", lambda rng: _s([
        chaikin_smooth([(12.0, 3.4), (19.2, 6.2), (18.6, 13.2), (12.0, 20.4), (5.4, 13.2), (4.8, 6.2), (12.0, 3.4)], 1),
        chaikin_smooth([(8.8, 12.2), (11.2, 14.6), (15.6, 9.6)], 1),
    ], rng, hw=0.84))
    reg["status-no-cloud"] = ("status", lambda rng: _s([
        cubic_pts((6.8, 16.8), (2.8, 16.8), (2.8, 11.2), (6.6, 10.8)),
        cubic_pts((6.6, 10.8), (7.6, 6.2), (14.4, 5.8), (16.2, 9.8)),
        cubic_pts((16.2, 9.8), (20.8, 9.8), (21.0, 16.8), (16.6, 16.8)),
        poly_pts([(6.8, 16.8), (16.6, 16.8)]), poly_pts([(4.8, 19.4), (19.2, 4.6)]),
    ], rng, hw=0.84))
    reg["status-firmware-lock"] = ("status", lambda rng: union_paths([
        _s([
            _box(5.6, 10.4, 12.8, 9.2, r=2.0),
            arc_pts(12.0, 10.4, 3.8, 4.8, 180, 360, steps=16),
            poly_pts([(3.4, 13.0), (5.4, 13.0)]), poly_pts([(3.4, 16.8), (5.4, 16.8)]),
            poly_pts([(18.6, 13.0), (20.6, 13.0)]), poly_pts([(18.6, 16.8), (20.6, 16.8)]),
        ], rng, hw=0.80),
        dot_path(12.0, 15.0, 1.35, 1.35, rng),
    ]))
    reg["status-star-outline"] = ("status", lambda rng: _s([_star_pts(12.0, 12.2, 8.8, 4.0)], rng, hw=0.82))

    def _star_filled(rng: random.Random) -> pathops.Path:
        poly = polygon_to_path(_star_pts(12.0, 12.2, 8.8, 4.1))
        rim = _s([_star_pts(12.0, 12.2, 8.8, 4.1)], rng, hw=0.55)
        return safe_op(poly, rim, pathops.PathOp.UNION)
    reg["status-star-filled"] = ("status", _star_filled)

    reg["action-check"] = ("action", lambda rng: _s([chaikin_smooth([(4.8, 12.6), (9.6, 17.4), (19.2, 6.8)], 1)], rng, hw=0.96))
    reg["action-edit"] = ("action", lambda rng: _s([
        chaikin_smooth([(15.6, 4.4), (19.6, 8.4), (8.8, 19.2), (4.4, 19.6), (4.8, 15.2), (15.6, 4.4)], 1),
        poly_pts([(13.4, 6.6), (17.4, 10.6)]),
    ], rng, hw=0.82))
    reg["action-trash"] = ("action", lambda rng: _s([
        poly_pts([(4.6, 6.8), (19.4, 6.8)]), chaikin_smooth([(9.2, 6.6), (9.6, 4.2), (14.4, 4.2), (14.8, 6.6)], 1),
        chaikin_smooth([(6.4, 7.0), (7.4, 19.6), (16.6, 19.6), (17.6, 7.0)], 1),
        poly_pts([(10.2, 10.4), (10.4, 16.4)]), poly_pts([(13.8, 10.4), (13.6, 16.4)]),
    ], rng, hw=0.82))
    reg["action-reset"] = ("action", lambda rng: _s([
        arc_pts(12.2, 12.2, 7.4, 7.4, -145, 145, steps=26), chaikin_smooth([(5.4, 4.8), (5.4, 9.4), (10.0, 9.2)], 1),
    ], rng, hw=0.86))
    reg["action-copy"] = ("action", lambda rng: _s([
        _box(8.4, 8.4, 11.4, 11.8, r=2.0),
        chaikin_smooth([(15.4, 8.2), (15.4, 4.2), (4.2, 4.2), (4.2, 15.6), (8.2, 15.6)], 1),
    ], rng, hw=0.80))
    reg["action-export"] = ("action", lambda rng: _s([
        poly_pts([(12.0, 14.6), (12.0, 4.0)]),
        chaikin_smooth([(8.0, 7.8), (12.0, 3.8), (16.0, 7.8)], 1),
        chaikin_smooth([(5.0, 13.4), (5.0, 19.6), (19.0, 19.6), (19.0, 13.4)], 1),
    ], rng, hw=0.84))
    reg["action-sponsor"] = ("action", lambda rng: _s([
        cubic_pts((12.0, 19.6), (3.4, 13.8), (3.4, 5.8), (8.2, 5.4)),
        cubic_pts((8.2, 5.4), (10.6, 5.2), (12.0, 7.2), (12.0, 8.6)),
        cubic_pts((12.0, 8.6), (12.0, 7.2), (13.4, 5.2), (15.8, 5.4)),
        cubic_pts((15.8, 5.4), (20.6, 5.8), (20.6, 13.8), (12.0, 19.6)),
    ], rng, hw=0.84))
    reg["action-info"] = ("action", lambda rng: union_paths([
        _s([_circle(12.0, 12.0, 8.6), poly_pts([(12.0, 11.2), (12.0, 16.4)])], rng, hw=0.84),
        dot_path(12.0, 8.0, 1.15, 1.15, rng),
    ]))
    reg["action-support"] = ("action", lambda rng: union_paths([
        _s([
            _circle(12.0, 12.0, 8.6),
            cubic_pts((9.8, 9.4), (10.0, 6.8), (14.4, 6.8), (14.4, 9.6)),
            cubic_pts((14.4, 9.6), (14.4, 11.4), (12.0, 11.8), (12.0, 13.6)),
        ], rng, hw=0.82),
        dot_path(12.0, 16.4, 1.15, 1.15, rng),
    ]))
    reg["action-warning"] = ("action", lambda rng: union_paths([
        _s([
            chaikin_smooth([(12.0, 4.0), (20.6, 19.2), (3.4, 19.2), (12.0, 4.0)], 1),
            poly_pts([(12.0, 9.6), (12.0, 14.2)]),
        ], rng, hw=0.84),
        dot_path(12.0, 16.8, 1.1, 1.1, rng),
    ]))

    return reg


def build_all_icons() -> dict[str, dict[str, str]]:
    ICONS_OUT_DIR.mkdir(parents=True, exist_ok=True)
    reg = build_icon_registry()
    manifest: dict[str, dict[str, str]] = {}

    for idx, (icon_id, (cat, builder)) in enumerate(reg.items()):
        rng = random.Random(20271000 + idx * 131)
        p = builder(rng)
        d = path_to_svg_d(p, rdp_eps=0.04, precision=2)
        if not d:
            raise RuntimeError(f"Empty path generated for icon: {icon_id}")
        svg_colored = wrap_svg([f'<path d="{d}" fill="{INK_BLACK}"/>'], 24, 24)
        (ICONS_OUT_DIR / f"{icon_id}.svg").write_text(svg_colored, "utf-8")
        manifest[icon_id] = {"category": cat, "viewBox": "0 0 24 24", "d": d}

    # Validate that every AudioModesPrompt & ActionButtonMode enum maps to an existing icon
    for enum_k, ic_id in AUDIO_MODE_ICON_MAP.items():
        if ic_id not in manifest:
            raise RuntimeError(f"AUDIO_MODE_ICON_MAP[{enum_k}] -> missing icon {ic_id}")
    for enum_k, ic_id in ACTION_BUTTON_ICON_MAP.items():
        if ic_id not in manifest:
            raise RuntimeError(f"ACTION_BUTTON_ICON_MAP[{enum_k}] -> missing icon {ic_id}")

    (ICONS_OUT_DIR / "icons-manifest.json").write_text(json.dumps(manifest, ensure_ascii=False, indent=2), "utf-8")
    (ICONS_OUT_DIR / "enum-icon-maps.json").write_text(
        json.dumps({"audioModesPrompt": AUDIO_MODE_ICON_MAP, "actionButtonMode": ACTION_BUTTON_ICON_MAP}, ensure_ascii=False, indent=2),
        "utf-8",
    )
    return manifest


if __name__ == "__main__":
    m = build_all_icons()
    print(f"Built {len(m)} pure monochrome hand-drawn UI icons in {ICONS_OUT_DIR}")
