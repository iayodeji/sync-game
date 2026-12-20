"""Generate hand-drawn-looking ink illustrations (heart, spider, tree) as SVG."""
import math
import random
import sys
from pathlib import Path

INK = "#16140F"
RED = "#C23A1A"
PAPER = "#F3EEE3"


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


