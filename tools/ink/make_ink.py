"""Generate hand-drawn-looking ink illustrations (heart, spider, tree) as SVG."""
import math
import random
import sys
from pathlib import Path

INK = "#16140F"
RED = "#C23A1A"
PAPER = "#F3EEE3"
OUT = Path(sys.argv[1])


def cr(pts, closed=False):
    """Catmull-Rom points to a smooth cubic path."""
    P = ([pts[-1]] + pts + pts[:2]) if closed else ([pts[0]] + pts + [pts[-1]])
    d = f"M{P[1][0]:.1f} {P[1][1]:.1f}"
    for i in range(1, len(P) - 2):
        p0, p1, p2, p3 = P[i - 1], P[i], P[i + 1], P[i + 2]
        c1 = (p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6)
        c2 = (p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6)
        d += f" C{c1[0]:.1f} {c1[1]:.1f} {c2[0]:.1f} {c2[1]:.1f} {p2[0]:.1f} {p2[1]:.1f}"
    return d + (" Z" if closed else "")


class Pen:
    def __init__(self, seed):
        self.r = random.Random(seed)
        self.parts = []
        self.defs = []
        self.n = 0

    def jit(self, pts, a):
        return [(x + self.r.uniform(-a, a), y + self.r.uniform(-a, a)) for x, y in pts]

    def stroke(self, pts, w, a=1.0, closed=False, col=INK, op=1.0, fill="none"):
        self.parts.append(
            f'<path d="{cr(self.jit(pts, a), closed)}" fill="{fill}" stroke="{col}" '
            f'stroke-width="{w:.2f}" stroke-linecap="round" stroke-linejoin="round" opacity="{op}"/>'
        )

    def ink(self, pts, closed=False, w=2.2, col=INK):
        """Two passes: a firm line and a lighter, looser echo, like a dip pen."""
        self.stroke(pts, w, 0.8, closed, col)
        self.stroke(pts, w * 0.45, 2.0, closed, col, 0.65)

    def fill(self, pts, col, op=1.0, dx=0, dy=0):
        moved = [(x + dx, y + dy) for x, y in pts]
        self.parts.append(f'<path d="{cr(self.jit(moved, 1.5), True)}" fill="{col}" opacity="{op}"/>')

    def clip(self, pts):
        self.n += 1
        cid = f"c{self.n}"
        self.defs.append(f'<clipPath id="{cid}"><path d="{cr(pts, True)}"/></clipPath>')
        return cid

    def clip_rect(self, x, y, w, h):
        self.n += 1
        cid = f"c{self.n}"
        self.defs.append(f'<clipPath id="{cid}"><rect x="{x}" y="{y}" width="{w}" height="{h}"/></clipPath>')
        return cid

    def hatch(self, clips, box, step, angle, w=1.0, keep=lambda k: True, op=0.9):
        x0, y0, x1, y1 = box
        cx, cy = (x0 + x1) / 2, (y0 + y1) / 2
        diag = math.hypot(x1 - x0, y1 - y0) / 2 + 10
        a = math.radians(angle)
        ux, uy = math.cos(a), math.sin(a)
        nx, ny = -uy, ux
        lines = []
        k = -diag
        while k <= diag:
            if keep(k):
                pts = []
                for t in (-diag, -diag / 3, diag / 3, diag):
                    pts.append((cx + nx * k + ux * t, cy + ny * k + uy * t))
                pts = self.jit(pts, step * 0.18)
                lines.append(
                    f'<path d="{cr(pts)}" fill="none" stroke="{INK}" stroke-width="{w * self.r.uniform(0.7, 1.2):.2f}" '
                    f'stroke-linecap="round" opacity="{op}"/>'
                )
            k += step * self.r.uniform(0.8, 1.2)
        inner = "".join(lines)
        for cid in reversed(clips):
            inner = f'<g clip-path="url(#{cid})">{inner}</g>'
        self.parts.append(inner)

    def dot(self, x, y, r, col=INK):
        self.parts.append(f'<circle cx="{x:.1f}" cy="{y:.1f}" r="{r:.2f}" fill="{col}"/>')

    def save(self, name, vb, label):
        svg = (
            f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{vb}" role="img" aria-label="{label}">'
            f'<defs>{"".join(self.defs)}</defs>{"".join(self.parts)}</svg>'
        )
        (OUT / name).write_text(svg, encoding="utf-8")


def ellipse(cx, cy, rx, ry, n=36, rot=0.0):
    out = []
    for i in range(n):
        t = 2 * math.pi * i / n
        x, y = rx * math.cos(t), ry * math.sin(t)
        out.append((cx + x * math.cos(rot) - y * math.sin(rot), cy + x * math.sin(rot) + y * math.cos(rot)))
    return out


def heart_pts(cx, cy, s, n=64):
    out = []
    for i in range(n):
        t = 2 * math.pi * i / n
        x = 16 * math.sin(t) ** 3
        y = -(13 * math.cos(t) - 5 * math.cos(2 * t) - 2 * math.cos(3 * t) - math.cos(4 * t))
        out.append((cx + x * s, cy + y * s))
    return out


def lerp(a, b, t):
    return (a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t)


# ---------------- Heart ----------------
p = Pen(11)
H = heart_pts(150, 128, 7.6)
p.fill(H, RED, 0.92, dx=10, dy=8)            # off-register colour, like a print
cid = p.clip(H)
p.hatch([cid], (20, 0, 280, 260), 7, 45, 1.0, keep=lambda k: k < 10)
p.hatch([cid], (20, 0, 280, 260), 9, -40, 0.9, keep=lambda k: k > 40, op=0.75)
p.ink(H, True, 2.6)
p.ink(heart_pts(150, 128, 7.25), True, 0.9)
# highlight on the upper left lobe
p.stroke([(72, 78), (82, 62), (100, 54), (116, 56)], 5, 0.6, col=PAPER)
p.stroke([(74, 80), (84, 64), (100, 57)], 1.4, 0.4)
# pulse marks around
for (x1, y1, x2, y2) in [(30, 40, 16, 28), (40, 22, 34, 6), (264, 40, 280, 26), (254, 20, 262, 4), (24, 150, 8, 154), (276, 150, 292, 154)]:
    p.ink([(x1, y1), lerp((x1, y1), (x2, y2), .5), (x2, y2)], w=2)
for _ in range(14):
    a = p.r.uniform(0, 2 * math.pi)
    rr = p.r.uniform(130, 150)
    p.dot(150 + rr * math.cos(a), 130 + rr * 0.85 * math.sin(a), p.r.uniform(0.8, 2.2))
p.save("heart.svg", "0 0 300 270", "Ink drawing of a heart")

# ---------------- Spider ----------------
p = Pen(5)
# thread with a slight sway
p.stroke([(150, 0), (151, 20), (149, 45), (150, 80)], 1.1, 0.5)
p.stroke([(150, 0), (150.5, 40), (150, 80)], 0.5, 1.2, op=0.6)
legs = [
    [(164, 92), (205, 52), (230, 44), (262, 78)],
    [(167, 99), (222, 78), (246, 86), (282, 128)],
    [(167, 106), (216, 124), (236, 150), (262, 196)],
    [(163, 112), (196, 156), (208, 184), (226, 236)],
]
for side in (1, -1):
    for leg in legs:
        pts = [(150 + side * (x - 150), y) for x, y in leg]
        p.ink(pts[:2], w=3.2)
        p.ink(pts[1:3], w=2.4)
        p.ink(pts[2:], w=1.6)
        p.dot(*pts[1], 2.6)
        p.dot(*pts[2], 1.8)
        # little hairs along the outer segments
        for (a, b) in (pts[1:3], pts[2:]):
            for t in (0.25, 0.5, 0.75):
                m = lerp(a, b, t)
                dx, dy = b[0] - a[0], b[1] - a[1]
                L = math.hypot(dx, dy)
                nx, ny = -dy / L, dx / L
                p.stroke([m, (m[0] + nx * 5 + dx / L * 3, m[1] + ny * 5 + dy / L * 3)], 0.8, 0.3)
# abdomen
A = ellipse(150, 152, 34, 42)
p.fill(A, PAPER)
ca = p.clip(A)
p.hatch([ca], (110, 105, 190, 200), 4.5, 50, 1.0)
p.hatch([ca], (110, 105, 190, 200), 6, -45, 0.8, keep=lambda k: k > -8, op=0.8)
p.fill(heart_pts(150, 150, 1.25, 40), PAPER)
p.fill(heart_pts(150, 150, 1.0, 40), RED)
p.ink(A, True, 2.6)
# head
C = ellipse(150, 96, 19, 17)
p.fill(C, PAPER)
cc = p.clip(C)
p.hatch([cc], (128, 76, 172, 116), 4, 30, 0.9, keep=lambda k: k > -2)
p.ink(C, True, 2.4)
for ex, ey, er in [(143, 88, 2.6), (157, 88, 2.6), (138, 93, 1.6), (162, 93, 1.6)]:
    p.dot(ex, ey, er)
    p.dot(ex - 0.8, ey - 0.8, er * 0.35, PAPER)
p.ink([(144, 110), (141, 117), (145, 121)], w=1.6)
p.ink([(156, 110), (159, 117), (155, 121)], w=1.6)
p.save("spider.svg", "0 0 300 250", "Ink drawing of a spider hanging from a thread")

# ---------------- Christmas tree ----------------
p = Pen(23)


def tier(apex, base_y, hw, bumps):
    ax, ay = apex
    pts = [apex]
    right = (ax + hw, base_y)
    for t in (0.35, 0.7):
        q = lerp(apex, right, t)
        pts.append((q[0] + 3, q[1]))
    pts.append(right)
    for i in range(1, bumps * 2):
        x = ax + hw - (2 * hw) * i / (bumps * 2)
        y = base_y + (7 if i % 2 else -1)
        pts.append((x, y))
    left = (ax - hw, base_y)
    pts.append(left)
    for t in (0.7, 0.35):
        q = lerp(apex, left, t)
        pts.append((q[0] - 3, q[1]))
    return pts


# pot and trunk
trunk = [(118, 248), (142, 248), (143, 286), (117, 286)]
p.fill(trunk, PAPER)
ct = p.clip(trunk)
p.hatch([ct], (110, 240, 150, 290), 4, 85, 1.0)
p.ink(trunk, True, 2)
pot = [(96, 284), (164, 284), (156, 314), (104, 314)]
p.fill(pot, RED, 0.95, dx=4, dy=3)
p.ink(pot, True, 2.4)
p.ink([(100, 296), (160, 296)], w=1.4)

tiers = [((130, 128), 256, 112, 6), ((130, 84), 192, 86, 5), ((130, 44), 128, 56, 4)]
for apex, by, hw, b in tiers:
    T = tier(apex, by, hw, b)
    p.fill(T, PAPER)
    c1 = p.clip(T)
    c2 = p.clip_rect(apex[0] + 4, apex[1] - 10, hw + 20, by - apex[1] + 30)
    p.hatch([c1, c2], (apex[0] - hw, apex[1], apex[0] + hw, by + 10), 4.6, 62, 0.95)
    p.hatch([c1], (apex[0] - hw, apex[1], apex[0] + hw, by + 10), 7, -55, 0.7, keep=lambda k: k > 18, op=0.6)
    p.ink(T, True, 2.4)
    # garland: a swag of small beads
    gy = apex[1] + (by - apex[1]) * 0.62
    gw = hw * 0.62
    for i in range(13):
        t = i / 12
        x = apex[0] - gw + 2 * gw * t
        y = gy + 10 * math.sin(math.pi * t) - 8 * t
        p.dot(x, y, 1.6)
# ornaments
for (x, y, filled) in [(96, 230, True), (168, 236, False), (130, 206, True), (110, 168, False), (156, 160, True), (128, 112, False), (62, 244, False), (204, 246, True)]:
    O = ellipse(x, y, 7, 7, 18)
    if filled:
        p.fill(O, RED)
    else:
        p.fill(O, PAPER)
    p.ink(O, True, 1.6)
    p.stroke([(x - 3, y - 2), (x - 1, y - 4)], 1.4, 0.2, col=PAPER if filled else INK)
    p.ink([(x, y - 7), (x, y - 11)], w=1.2)
# star
star = []
for i in range(10):
    a = -math.pi / 2 + i * math.pi / 5
    r = 17 if i % 2 == 0 else 7.5
    star.append((130 + r * math.cos(a), 30 + r * math.sin(a)))
p.fill(star, RED)
p.ink(star + [star[0]], False, 2)
for i in range(8):
    a = i * math.pi / 4 + 0.2
    p.ink([(130 + 23 * math.cos(a), 30 + 23 * math.sin(a)), (130 + 31 * math.cos(a), 30 + 31 * math.sin(a))], w=1.4)
# snow
for _ in range(34):
    x, y = p.r.uniform(10, 250), p.r.uniform(10, 300)
    inside = abs(x - 130) < (y - 40) * 0.9 and 40 < y < 262
    if not inside and not (90 < x < 170 and y > 240):
        p.dot(x, y, p.r.uniform(0.9, 2.3))
p.save("tree.svg", "0 0 260 320", "Ink drawing of a Christmas tree with ornaments and a star")
print("ok")
