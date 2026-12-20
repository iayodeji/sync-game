"""Second set of ink illustrations for the Sync canvas, plus the background tile and corner web."""
import math
import sys
from pathlib import Path

import ink_lib
from ink_lib import INK, PAPER, RED, Pen, ellipse, heart_pts, lerp

ink_lib.OUT = Path(sys.argv[1])


def rrect(x, y, w, h, r, n=5):
    """Rounded rectangle as a point list."""
    pts = []
    for cx, cy, a0 in ((x + w - r, y + r, -90), (x + w - r, y + h - r, 0), (x + r, y + h - r, 90), (x + r, y + r, 180)):
        for i in range(n + 1):
            a = math.radians(a0 + 90 * i / n)
            pts.append((cx + r * math.cos(a), cy + r * math.sin(a)))
    return pts


def poly_closed(pts):
    return pts + [pts[0]]


def steam(p, x, y, h=34, amp=5, phase=0):
    pts = [(x + amp * math.sin(phase + t * 1.4), y - t * h / 6) for t in range(7)]
    p.ink(pts, w=1.3)


def sparkle(p, x, y, s=8, col=INK):
    p.ink([(x - s, y), (x + s, y)], w=1.3, col=col)
    p.ink([(x, y - s), (x, y + s)], w=1.3, col=col)
    p.ink([(x - s * .5, y - s * .5), (x + s * .5, y + s * .5)], w=.8, col=col)


def ring_hatch(p, cx, cy, r_out, r_in, step=4, angle=60):
    p.n += 1
    cid = f"c{p.n}"
    outer = ellipse(cx, cy, r_out, r_out, 48)
    inner = list(reversed(ellipse(cx, cy, r_in, r_in, 48)))
    d = ink_lib.cr(outer, True) + " " + ink_lib.cr(inner, True)
    p.defs.append(f'<clipPath id="{cid}"><path d="{d}" clip-rule="evenodd"/></clipPath>')
    p.hatch([cid], (cx - r_out, cy - r_out, cx + r_out, cy + r_out), step, angle, 0.9)


def shade(p, shape, box, step=4.5, angle=60, side=None):
    """Hatch a shape, optionally only right of x=side."""
    c1 = p.clip(shape)
    clips = [c1]
    if side is not None:
        clips.append(p.clip_rect(side, box[1] - 5, box[2] - side + 10, box[3] - box[1] + 10))
    p.hatch(clips, box, step, angle, 0.95)


# ---------------- phone with a message popping out ----------------
p = Pen(31)
body = rrect(58, 40, 78, 140, 16)
p.fill(body, PAPER)
shade(p, body, (58, 40, 136, 180), 4.2, 70, side=112)
p.ink(body, True, 2.4)
screen = rrect(66, 58, 62, 100, 6)
p.ink(screen, True, 1.2)
p.ink([(88, 49), (106, 49)], w=2)
p.dot(97, 169, 3.2)
for i, y in enumerate((74, 86, 98)):
    p.ink([(72, y), (72 + (40 if i % 2 == 0 else 28), y)], w=1.2)
bub = rrect(108, 18, 72, 48, 14)
p.fill(bub, RED, 0.95, dx=4, dy=3)
p.ink(bub + [bub[0]], False, 2.2)
p.ink([(122, 64), (114, 78), (134, 66)], w=2)
for x in (128, 144, 160):
    p.dot(x, 42, 3.4)
for a in (-40, -10, 20):
    r = math.radians(a)
    p.ink([(186 + 6 * math.cos(r), 40 + 14 * math.sin(r)), (196 + 6 * math.cos(r), 40 + 22 * math.sin(r))], w=1.4)
p.save("phone.svg", "0 0 210 200", "Ink drawing of a phone with a message popping out")

# ---------------- thought bubble with a question mark ----------------
p = Pen(37)
cloud = []
for i in range(72):
    t = 2 * math.pi * i / 72
    r = 1 + 0.10 * abs(math.sin(4.5 * t))
    cloud.append((105 + 70 * r * math.cos(t), 85 + 52 * r * math.sin(t)))
p.fill(cloud, RED, 0.92, dx=6, dy=5)
p.fill(cloud, PAPER)
shade(p, cloud, (30, 25, 185, 150), 5, 55, side=130)
p.ink(cloud, True, 2.4)
q = [(88, 70), (90, 58), (104, 52), (118, 58), (120, 72), (110, 82), (104, 90), (104, 100)]
p.ink(q, w=4.2, col=RED)
p.dot(104, 114, 4.2, RED)
for (x, y, r) in ((58, 150, 11), (40, 172, 7), (28, 188, 4)):
    c = ellipse(x, y, r, r, 16)
    p.fill(c, PAPER)
    p.ink(c, True, 1.8)
p.save("thought.svg", "0 0 200 200", "Ink drawing of a thought bubble with a question mark")

# ---------------- stopwatch ----------------
p = Pen(41)
cx, cy = 100, 112
p.fill(ellipse(cx, cy, 66, 66, 48), RED, 0.9, dx=6, dy=5)
p.fill(ellipse(cx, cy, 66, 66, 48), PAPER)
ring_hatch(p, cx, cy, 66, 57, 3.6, 60)
p.ink(ellipse(cx, cy, 66, 66, 48), True, 2.6)
p.ink(ellipse(cx, cy, 57, 57, 48), True, 1.4)
for i in range(60):
    a = math.radians(i * 6 - 90)
    r1 = 46 if i % 5 == 0 else 51
    p.stroke([(cx + r1 * math.cos(a), cy + r1 * math.sin(a)), (cx + 54 * math.cos(a), cy + 54 * math.sin(a))],
             2 if i % 5 == 0 else 0.8, 0.3)
crown = rrect(88, 26, 24, 16, 4)
p.fill(crown, PAPER)
p.ink(crown, True, 2)
p.ink([(94, 42), (94, 48)], w=2)
p.ink([(106, 42), (106, 48)], w=2)
side_btn = [(148, 54), (160, 42), (168, 50), (156, 62)]
p.ink(side_btn, True, 2)
a = math.radians(-35)
p.ink([(cx, cy), (cx + 44 * math.cos(a), cy + 44 * math.sin(a))], w=3.2, col=RED)
p.ink([(cx, cy), (cx - 12 * math.cos(a), cy - 12 * math.sin(a))], w=2.2, col=RED)
p.dot(cx, cy, 5)
p.dot(cx, cy, 2, PAPER)
for (x1, y1, x2, y2) in ((22, 80, 6, 76), (20, 104, 2, 104), (24, 128, 8, 134)):
    p.ink([(x1, y1), (x2, y2)], w=2)
p.save("stopwatch.svg", "0 0 200 190", "Ink drawing of a stopwatch")

# ---------------- two cups clinking ----------------
p = Pen(43)


def mug(p, ox, oy, ang, filled):
    p.parts.append(f'<g transform="rotate({ang} {ox} {oy})">')
    body = [(ox - 30, oy - 40), (ox + 30, oy - 40), (ox + 26, oy + 38), (ox + 18, oy + 46), (ox - 18, oy + 46), (ox - 26, oy + 38)]
    if filled:
        p.fill(body, RED, 0.92, dx=4, dy=3)
    p.fill(body, PAPER, 0.0)
    shade(p, body, (ox - 32, oy - 42, ox + 32, oy + 48), 4, 70, side=ox + 6)
    p.ink(body, True, 2.3)
    p.ink(ellipse(ox, oy - 40, 30, 6, 24), True, 1.6)
    h = [(ox + 28, oy - 22), (ox + 46, oy - 20), (ox + 50, oy), (ox + 42, oy + 16), (ox + 25, oy + 18)]
    p.ink(h, w=2.4)
    p.parts.append("</g>")


mug(p, 66, 112, 14, True)
mug(p, 150, 112, -14, False)
p.parts.append('<g transform="translate(216 0) scale(-1 1)">')
p.parts.append("</g>")
for (x1, y1, x2, y2) in ((108, 44, 104, 26), (118, 46, 126, 30), (98, 52, 86, 40)):
    p.ink([(x1, y1), (x2, y2)], w=2, col=RED)
steam(p, 58, 54, 30, 4, 0)
steam(p, 158, 54, 30, 4, 1.5)
p.save("cups.svg", "0 0 216 180", "Ink drawing of two mugs clinking")

# ---------------- pot of jollof ----------------
p = Pen(47)
heap = []
for i in range(30):
    t = math.pi * i / 29
    heap.append((100 - 62 * math.cos(t), 84 - 40 * math.sin(t) ** 0.8))
p.fill(heap + [(162, 92), (38, 92)], RED, 0.95)
for _ in range(70):
    x = p.r.uniform(48, 152)
    top = 84 - 40 * max(0, 1 - ((x - 100) / 62) ** 2) ** 0.4
    y = p.r.uniform(top + 4, 88)
    a = p.r.uniform(0, math.pi)
    p.stroke([(x, y), (x + 4 * math.cos(a), y + 4 * math.sin(a))], 1.2, 0.2, col=PAPER, op=0.85)
p.ink(heap, w=2)
pot = [(30, 92), (170, 92), (166, 130), (152, 156), (100, 166), (48, 156), (34, 130)]
p.fill(pot, PAPER)
shade(p, pot, (28, 90, 172, 168), 4.2, 65, side=118)
p.ink(pot, True, 2.6)
p.ink(ellipse(100, 92, 72, 9, 32), True, 2.2)
for side in (1, -1):
    hx = 100 + side * 76
    p.ink([(100 + side * 68, 104), (hx + side * 10, 100), (hx + side * 12, 112), (100 + side * 66, 116)], w=2.4)
for i, x in enumerate((70, 100, 130)):
    steam(p, x, 40, 34, 5, i)
p.ink([(52, 178), (148, 178)], w=1.2)
p.save("jollof.svg", "0 0 200 190", "Ink drawing of a pot of jollof rice, steaming")

# ---------------- cassette tape ----------------
p = Pen(53)
cas = rrect(18, 40, 184, 116, 10)
p.fill(cas, PAPER)
shade(p, cas, (18, 40, 202, 156), 4.4, 62, side=150)
p.ink(cas, True, 2.5)
label = rrect(34, 52, 152, 58, 6)
p.fill(label, RED, 0.95, dx=3, dy=2)
p.ink(label, True, 1.6)
p.ink([(44, 64), (120, 64)], w=1.6)
win = rrect(62, 74, 96, 28, 12)
p.fill(win, PAPER)
p.ink(win, True, 1.8)
for x in (80, 140):
    p.ink(ellipse(x, 88, 10, 10, 20), True, 1.8)
    for k in range(6):
        a = k * math.pi / 3
        p.ink([(x + 4 * math.cos(a), 88 + 4 * math.sin(a)), (x + 8 * math.cos(a), 88 + 8 * math.sin(a))], w=1.1)
p.ink([(90, 96), (110, 99), (130, 96)], w=1)
trap = [(52, 156), (64, 130), (156, 130), (168, 156)]
p.ink(trap, False, 1.8)
for x in (82, 110, 138):
    p.ink(ellipse(x, 143, 4, 4, 12), True, 1.2)
p.ink([(204, 74), (214, 86), (208, 104), (216, 120)], w=1.4)
p.save("cassette.svg", "0 0 220 180", "Ink drawing of a cassette tape")

# ---------------- chili pepper ----------------
p = Pen(59)
chili = [(64, 52), (90, 46), (118, 56), (140, 80), (154, 112), (160, 146), (168, 172), (156, 176), (134, 160), (112, 132),
         (88, 104), (66, 84), (58, 66)]
p.fill(chili, RED, 0.95, dx=4, dy=3)
cc = p.clip([(x + 4, y + 3) for x, y in chili])
p.hatch([cc], (50, 40, 175, 185), 5, 50, 0.9, keep=lambda k: k > 12)
p.ink(chili, True, 2.5)
p.ink([(76, 62), (100, 60), (120, 72)], w=3, col=PAPER)
stem = [(60, 56), (46, 40), (40, 22), (50, 20), (56, 36), (72, 50)]
p.fill(stem, PAPER)
shade(p, stem, (38, 18, 74, 58), 3, 40)
p.ink(stem, True, 2)
p.ink([(56, 58), (70, 44), (86, 50)], w=2)
for i, x in enumerate((112, 140, 168)):
    pts = [(x + 5 * math.sin(i + t * 1.6), 40 - t * 5) for t in range(7)]
    p.ink(pts, w=1.6, col=RED if i == 1 else INK)
p.save("chili.svg", "0 0 200 190", "Ink drawing of a hot chili pepper")

# ---------------- signpost (would you rather) ----------------
p = Pen(61)
post = [(94, 30), (106, 30), (108, 176), (92, 176)]
p.fill(post, PAPER)
shade(p, post, (90, 28, 110, 178), 3.4, 80)
p.ink(post, True, 2.2)
left = [(30, 58), (96, 52), (96, 82), (30, 86), (14, 72)]
right = [(104, 94), (176, 90), (192, 106), (176, 122), (104, 124)]
p.fill(right, RED, 0.95, dx=3, dy=3)
p.fill(left, PAPER)
shade(p, left, (12, 50, 98, 88), 4, 60)
p.ink(left, True, 2.2)
p.ink(right, True, 2.2)
p.ink([(36, 68), (80, 66)], w=1.4)
p.ink([(116, 106), (164, 104)], w=1.4, col=PAPER)
for x in (70, 84, 118, 132, 150):
    p.ink([(x, 178), (x - 4, 166)], w=1.2)
    p.ink([(x + 4, 178), (x + 8, 168)], w=1.2)
p.ink([(40, 180), (170, 180)], w=1.4)
p.save("signpost.svg", "0 0 200 190", "Ink drawing of a signpost pointing two ways")

# ---------------- iceberg (deep end) ----------------
p = Pen(67)
p.fill(ellipse(160, 36, 18, 18, 24), RED, 0.95)
tip = [(64, 78), (84, 52), (98, 40), (112, 56), (128, 50), (146, 78)]
below = [(46, 80), (164, 80), (178, 112), (168, 146), (140, 172), (104, 182), (70, 170), (44, 140), (34, 106)]
p.fill(tip + [(64, 78)], PAPER)
shade(p, tip + [(146, 80), (64, 80)], (60, 36, 150, 82), 4, 60, side=104)
p.ink(tip, w=2.4)
p.ink([(98, 40), (100, 62), (112, 56)], w=1.2)
cb = p.clip(below)
p.hatch([cb], (30, 78, 182, 186), 5.5, 35, 0.8, op=0.7)
p.hatch([cb], (30, 78, 182, 186), 7, -40, 0.7, keep=lambda k: k > 0, op=0.5)
p.stroke(below + [below[0]], 1.6, 1.2, op=0.8)
water = [(6, 80), (30, 76), (54, 82), (78, 77), (102, 82), (126, 77), (150, 82), (174, 77), (196, 80)]
p.ink(water, w=2.2)
for x in (20, 60, 140, 180):
    p.ink([(x - 8, 96), (x + 8, 96)], w=0.9)
p.save("wave.svg", "0 0 200 190", "Ink drawing of an iceberg, mostly under water")

# ---------------- squad (three speech bubbles) ----------------
p = Pen(71)
for (x, y, w, h, col, tail) in ((18, 30, 98, 62, PAPER, (40, 92, 30, 112, 58, 92)),
                                (86, 66, 100, 64, RED, (160, 130, 172, 150, 146, 130)),
                                (34, 108, 92, 58, PAPER, (60, 166, 50, 184, 80, 166))):
    b = rrect(x, y, w, h, 18)
    if col == RED:
        p.fill(b, RED, 0.95, dx=3, dy=3)
    else:
        p.fill(b, PAPER)
        shade(p, b, (x, y, x + w, y + h), 4.4, 60, side=x + w * 0.62)
    p.ink(b, True, 2.2)
    p.ink([(tail[0], tail[1]), (tail[2], tail[3]), (tail[4], tail[5])], w=2)
p.ink([(36, 52), (92, 52)], w=1.4)
p.ink([(36, 66), (76, 66)], w=1.4)
for x in (112, 132, 152):
    p.dot(x, 98, 3.6, PAPER)
p.ink(heart_pts(80, 136, 0.9, 32), True, 1.8, col=RED)
p.save("squad.svg", "0 0 200 200", "Ink drawing of three overlapping speech bubbles")

# ---------------- trophy ----------------
p = Pen(73)
cup = [(54, 34), (146, 34), (142, 70), (128, 96), (112, 108), (88, 108), (72, 96), (58, 70)]
p.fill(cup, RED, 0.92, dx=5, dy=4)
p.fill(cup, PAPER)
shade(p, cup, (52, 32, 148, 110), 4, 65, side=112)
p.ink(cup, True, 2.6)
p.ink(ellipse(100, 34, 46, 6, 28), True, 1.6)
for s in (1, -1):
    p.ink([(100 + s * 46, 44), (100 + s * 64, 46), (100 + s * 62, 70), (100 + s * 36, 86)], w=2.4)
stem = [(92, 108), (108, 108), (106, 134), (94, 134)]
p.ink(stem, True, 2)
base = rrect(68, 134, 64, 24, 4)
p.fill(base, PAPER)
shade(p, base, (66, 132, 134, 160), 3.6, 70)
p.ink(base, True, 2.2)
star = []
for i in range(10):
    a = -math.pi / 2 + i * math.pi / 5
    r = 13 if i % 2 == 0 else 5.6
    star.append((100 + r * math.cos(a), 64 + r * math.sin(a)))
p.fill(star, RED)
p.ink(star + [star[0]], False, 1.6)
sparkle(p, 28, 40, 8)
sparkle(p, 176, 28, 6, RED)
sparkle(p, 172, 116, 7)
p.save("trophy.svg", "0 0 200 170", "Ink drawing of a trophy with a star")

# ---------------- corner web ----------------
p = Pen(79)
R = 300
spokes = [math.radians(a) for a in (3, 17, 32, 47, 62, 76, 88)]
for a in spokes:
    p.stroke([(R, 0), (R - 310 * math.cos(a) * 1.0, 310 * math.sin(a))], 1.1, 1.2)
for ring in range(1, 9):
    rr = ring * 34 + p.r.uniform(-4, 4)
    for a1, a2 in zip(spokes, spokes[1:]):
        p1 = (R - rr * math.cos(a1), rr * math.sin(a1))
        p2 = (R - rr * math.cos(a2), rr * math.sin(a2))
        mid = lerp(p1, p2, .5)
        sag = (mid[0] + (R - mid[0]) * 0.07, mid[1] - mid[1] * 0.07)
        p.stroke([p1, sag, p2], 0.9, 0.6, op=0.9)
for _ in range(8):
    a = p.r.choice(spokes)
    rr = p.r.uniform(60, 280)
    p.dot(R - rr * math.cos(a), rr * math.sin(a), p.r.uniform(1.2, 2.2))
p.save("web.svg", "0 0 300 300", "Ink drawing of a spider web in a corner")

# ---------------- background tile ----------------
p = Pen(83)
T = 720


def doodle(p, kind):
    if kind == "heart":
        p.ink(heart_pts(0, 0, 0.75, 28), True, 1.4)
    elif kind == "star":
        st = []
        for i in range(10):
            a = -math.pi / 2 + i * math.pi / 5
            r = 10 if i % 2 == 0 else 4.5
            st.append((r * math.cos(a), r * math.sin(a)))
        p.ink(st + [st[0]], False, 1.3)
    elif kind == "spark":
        sparkle(p, 0, 0, 7)
    elif kind == "q":
        p.ink([(-6, -8), (-4, -14), (4, -15), (8, -9), (2, -3), (0, 3)], w=1.6)
        p.dot(0, 10, 1.8)
    elif kind == "bubble":
        b = rrect(-14, -10, 28, 18, 7, 3)
        p.ink(b, True, 1.3)
        p.ink([(-6, 8), (-10, 15), (0, 8)], w=1.2)
    elif kind == "spiral":
        p.ink([(math.cos(t * .5) * t * .9, math.sin(t * .5) * t * .9) for t in range(0, 22)], w=1.2)
    elif kind == "bolt":
        p.ink([(2, -14), (-6, 1), (2, 1), (-3, 14)], w=1.5)
    elif kind == "hatch":
        for k in range(5):
            p.ink([(-12 + k * 5, 10), (-4 + k * 5, -10)], w=0.9)
    elif kind == "dots":
        for _ in range(4):
            p.dot(p.r.uniform(-10, 10), p.r.uniform(-10, 10), p.r.uniform(0.8, 1.8))
    elif kind == "loop":
        p.ink([(-16, 4), (-8, -6), (0, 4), (8, -6), (16, 4)], w=1.2)


kinds = ["heart", "heart", "star", "spark", "q", "bubble", "bubble", "spiral", "bolt", "hatch", "dots", "loop", "spark", "star"]
cells = 6
step = T / cells
centers = {}
for gy in range(cells):
    for gx in range(cells):
        x = gx * step + step / 2 + p.r.uniform(-step * .3, step * .3)
        y = gy * step + step / 2 + p.r.uniform(-step * .3, step * .3)
        kind = p.r.choice(kinds)
        centers[(gx, gy)] = (x, y)
        red = p.r.random() < 0.12
        op = 0.34 if red else 0.2
        p.parts.append(f'<g transform="translate({x:.1f} {y:.1f}) rotate({p.r.uniform(-30, 30):.0f}) scale({p.r.uniform(.8, 1.25):.2f})" opacity="{op}">')
        start = len(p.parts)
        doodle(p, kind)
        if red:
            for i in range(start, len(p.parts)):
                p.parts[i] = p.parts[i].replace(INK, RED)
        p.parts.append("</g>")
for gy in range(cells):
    for gx in range(cells - 1):
        if p.r.random() < 0.45:
            x1, y1 = centers[(gx, gy)]
            x2, y2 = centers[(gx + 1, gy)] if p.r.random() < 0.6 or gy == cells - 1 else centers[(gx, gy + 1)]
            mx, my = (x1 + x2) / 2, (y1 + y2) / 2 + p.r.uniform(8, 22)
            dx, dy = x2 - x1, y2 - y1
            L = math.hypot(dx, dy)
            s1 = (x1 + dx / L * 18, y1 + dy / L * 18)
            s2 = (x2 - dx / L * 18, y2 - dy / L * 18)
            red = p.r.random() < 0.15
            p.parts.append(f'<path d="{ink_lib.cr(p.jit([s1, (mx, my), s2], 2))}" fill="none" stroke="{RED if red else INK}" '
                           f'stroke-width="0.8" stroke-dasharray="1 5" stroke-linecap="round" opacity="{0.35 if red else 0.22}"/>')
svg_name = "bg-tile.svg"
p.save(svg_name, f"0 0 {T} {T}", "")
txt = (ink_lib.OUT / svg_name).read_text(encoding="utf-8").replace(' role="img" aria-label=""', ' aria-hidden="true"')
(ink_lib.OUT / svg_name).write_text(txt, encoding="utf-8")
print("ok")
