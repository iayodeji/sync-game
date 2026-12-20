"""Ink drawings for Rep Your Uni: clashing crests, a mortarboard and a pennant,
in the same hand as the other drawings, with Nigerian green."""
import math
import sys
from pathlib import Path

import ink_lib
from ink_lib import INK, PAPER, RED, Pen, ellipse, lerp

GREEN = "#008751"
ink_lib.OUT = Path(sys.argv[1])


def densify(pts, n=8):
    """Add points along each edge so smoothing keeps straight sides and sharp corners."""
    out = []
    for i in range(len(pts)):
        a, b = pts[i], pts[(i + 1) % len(pts)]
        for k in range(n):
            out.append(lerp(a, b, k / n))
    return out


def rot(pts, cx, cy, deg):
    a = math.radians(deg)
    return [(cx + (x - cx) * math.cos(a) - (y - cy) * math.sin(a), cy + (x - cx) * math.sin(a) + (y - cy) * math.cos(a)) for x, y in pts]


def shield(cx, cy, w, h):
    pts = [(cx - w / 2, cy - h / 2), (cx - w / 4, cy - h / 2 - 6), (cx, cy - h / 2 + 2), (cx + w / 4, cy - h / 2 - 6),
           (cx + w / 2, cy - h / 2), (cx + w / 2, cy + h * 0.05)]
    for i in range(1, 8):
        t = i / 8
        pts.append((cx + w / 2 * math.cos(t * math.pi / 2), cy + h * 0.05 + (h * 0.45) * math.sin(t * math.pi / 2)))
    for i in range(1, 8):
        t = i / 8
        pts.append((cx - w / 2 * math.sin(t * math.pi / 2), cy + h / 2 - (h * 0.45) * (1 - math.cos(t * math.pi / 2))))
    pts.append((cx - w / 2, cy + h * 0.05))
    return pts


def draw_shield(p, cx, cy, deg, col, stripes):
    s = rot(shield(cx, cy, 96, 124), cx, cy, deg)
    p.fill(s, col, 0.95, dx=6, dy=5)
    p.fill(s, PAPER, 0.0)
    c = p.clip(s)
    p.hatch([c], (cx - 70, cy - 80, cx + 70, cy + 80), 4.4, 60 + deg, 0.9, keep=lambda k: k > 6)
    p.ink(s, True, 2.6)
    inner = rot(shield(cx, cy, 78, 104), cx, cy, deg)
    p.ink(inner, True, 1.1)
    if stripes:
        # green-white-green: two bands of colour, white middle
        for x0 in (-39, 13):
            band = rot([(cx + x0, cy - 50), (cx + x0 + 26, cy - 50), (cx + x0 + 26, cy + 40), (cx + x0, cy + 30)], cx, cy, deg)
            cb = p.clip(rot(shield(cx, cy, 78, 104), cx, cy, deg))
            p.parts.append(f'<g clip-path="url(#{cb})">')
            p.fill(band, GREEN, 0.95)
            p.parts.append("</g>")
    else:
        star = []
        for i in range(10):
            a = -math.pi / 2 + i * math.pi / 5
            r = 20 if i % 2 == 0 else 8.5
            star.append((cx + r * math.cos(a), cy - 4 + r * math.sin(a)))
        star = rot(star, cx, cy, deg)
        p.fill(star, RED)
        p.ink(star + [star[0]], False, 1.6)


# ---------------- crests clashing ----------------
p = Pen(101)
draw_shield(p, 96, 118, -16, GREEN, True)
draw_shield(p, 204, 118, 16, RED, False)
for (x1, y1, x2, y2, col) in ((150, 40, 150, 14, INK), (136, 46, 122, 24, RED), (164, 46, 178, 24, GREEN),
                             (128, 60, 108, 52, INK), (172, 60, 192, 52, INK)):
    p.ink([(x1, y1), lerp((x1, y1), (x2, y2), .5), (x2, y2)], w=2.2, col=col)
bolt = [(152, 58), (140, 86), (154, 86), (144, 112)]
p.ink(bolt, w=3.2, col=RED)
for _ in range(14):
    a = p.r.uniform(0, 2 * math.pi)
    rr = p.r.uniform(120, 140)
    p.dot(150 + rr * math.cos(a), 130 + rr * 0.6 * math.sin(a), p.r.uniform(0.8, 2))
p.save("clash.svg", "0 0 300 240", "Ink drawing of two university crests clashing")

# ---------------- mortarboard ----------------
p = Pen(103)
top = [(100, 30), (186, 62), (100, 94), (14, 62)]
p.fill(top, PAPER)
ct = p.clip(top)
p.hatch([ct], (10, 26, 190, 98), 4.2, 20, 0.9)
p.ink(top, True, 2.6)
band = [(52, 80), (148, 80), (146, 120), (124, 132), (76, 132), (54, 120)]
p.fill(band, GREEN, 0.95, dx=4, dy=3)
p.fill(band, PAPER, 0.0)
cb = p.clip(band)
p.hatch([cb], (50, 78, 150, 134), 4, 70, 0.9, keep=lambda k: k > 4)
p.ink(band, True, 2.4)
p.ink([(100, 62), (150, 74), (160, 118)], w=1.8)
tassel = [(154, 118), (166, 118), (170, 150), (150, 150)]
p.fill(tassel, GREEN)
p.ink(tassel, True, 1.6)
for x in (154, 158, 162, 166):
    p.ink([(x, 136), (x - 1, 150)], w=0.9)
p.dot(100, 62, 4)
p.save("mortarboard.svg", "0 0 200 160", "Ink drawing of a graduation cap")

# ---------------- pennant ----------------
p = Pen(107)
p.ink([(40, 18), (42, 180)], w=3)
p.dot(40, 16, 4)
flag = [(42, 26), (176, 58), (42, 92)]
thirds = [lerp(flag[0], flag[1], t) for t in (1 / 3, 2 / 3)]
low = [lerp(flag[2], flag[1], t) for t in (1 / 3, 2 / 3)]
band1 = [flag[0], thirds[0], low[0], flag[2]]
band3 = [thirds[1], flag[1], low[1]]
p.fill(densify(band1), GREEN, 0.95, dx=3, dy=2)
p.fill(densify(band3), GREEN, 0.95, dx=3, dy=2)
p.ink(densify(flag), True, 2.4)
p.ink([thirds[0], low[0]], w=1.4)
p.ink([thirds[1], low[1]], w=1.4)
for i in range(3):
    y = 120 + i * 14
    p.ink([(52, y), (60 + 6 * math.sin(i), y + 2)], w=0.8)
p.save("pennant.svg", "0 0 200 190", "Ink drawing of a green-white-green pennant")
print("ok")
