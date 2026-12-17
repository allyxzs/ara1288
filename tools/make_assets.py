#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
NUM = "1288"; TITLE = "Projects Assistant"; SUB = "Milestones · invoices · follow-ups"
ACCENT = "#a3c585"; ACCENT2 = "#5f8d6a"; HERO = "lanes"
CARDS = [('OVERDUE', '2'), ('DUE TODAY', '1'), ('OPEN INVOICES', '31,500')]
BG = (12, 23, 16)
def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2], 16) for i in (1, 3, 5))
def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), BG); d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=tuple(min(255, BG[i] + int(26 * y / H)) for i in range(3)))
    d.ellipse([-200, -240, 440, 320], fill=hx(ACCENT) + (52,))
    d.ellipse([800, 430, 1380, 920], fill=hx(ACCENT2) + (42,))
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    d.text((72, 50), "ARA " + NUM + " · " + TITLE, font=font(25, True), fill=(242, 246, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(10, 10, 24) if i == 0 else (225, 232, 250))
    d.text((52, 118), SUB, font=font(29, True), fill=(244, 248, 255))
    d.rounded_rectangle([48, 180, 700, 690], 32, fill=(255, 255, 255, 15), outline=(255, 255, 255, 50), width=2)
    if HERO == "rings":
        vals = [(0.62, "62%"), (0.55, "55%"), (0.88, "88%")]
        for i, (v, lab) in enumerate(vals):
            cx, cy, r = 180 + i * 200, 360, 78
            d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=(255, 255, 255, 45), width=20)
            d.arc([cx - r, cy - r, cx + r, cy + r], -90, -90 + 360 * v * (0.75 + 0.25 * t), fill=hx(ACCENT if i % 2 == 0 else ACCENT2), width=20)
            d.text((cx - 34, cy - 20), lab, font=font(34, True), fill=(255, 255, 255))
        for i, v in enumerate([0.57, 0.72, 0.45, 1.11]):
            y = 520 + i * 38
            d.rounded_rectangle([100, y, 640, y + 20], 10, fill=(255, 255, 255, 32))
            d.rounded_rectangle([100, y, 100 + min(540, 540 * v) * (0.8 + 0.2 * t), y + 20], 10, fill=hx(ACCENT2 if v > 1 else ACCENT))
    elif HERO == "lanes":
        cols = [("OVERDUE", (248, 113, 113)), ("TODAY", hx(ACCENT)), ("THIS WEEK", hx(ACCENT2)), ("LATER", (148, 196, 168))]
        for i, (lab, col) in enumerate(cols):
            x = 84 + i * 156
            d.rounded_rectangle([x, 220, x + 140, 650], 22, fill=(255, 255, 255, 14), outline=col + (200,), width=2)
            d.text((x + 14, 238), lab, font=font(17, True), fill=col)
            for j in range(3 - (i % 2)):
                y = 290 + j * 118 + int(6 * t) * (j + 1)
                d.rounded_rectangle([x + 14, y, x + 126, y + 92], 16, fill=(255, 255, 255, 26))
                d.ellipse([x + 26, y + 16, x + 50, y + 40], outline=col, width=4)
                d.line([(x + 30, y + 28), (x + 37, y + 35), (x + 47, y + 21)], fill=col, width=4)
                d.rounded_rectangle([x + 26, y + 56, x + 112, y + 66], 5, fill=(255, 255, 255, 90))
                d.rounded_rectangle([x + 26, y + 72, x + 88, y + 80], 4, fill=(255, 255, 255, 55))
    elif HERO == "sliders":
        rows = [("WEEKS", 0.38), ("TEAM", 0.30), ("COST / WEEK", 0.45), ("REVENUE", 0.52)]
        for i, (lab, v) in enumerate(rows):
            y = 258 + i * 104
            d.text((100, y - 34), lab, font=font(20, True), fill=(255, 230, 244))
            d.rounded_rectangle([100, y, 640, y + 16], 8, fill=(255, 255, 255, 36))
            x = 100 + 540 * min(1.0, v * (0.82 + 0.36 * t))
            d.rounded_rectangle([100, y, x, y + 16], 8, fill=hx(ACCENT))
            d.ellipse([x - 24, y - 16, x + 24, y + 32], fill=hx(ACCENT2), outline=(255, 255, 255), width=4)
            for k in range(9):
                tx = 100 + k * 67
                d.line([(tx, y + 26), (tx, y + 38)], fill=(255, 255, 255, 80), width=3)
    else:  # map
        for x in range(90, 700, 86):
            d.line([(x, 200), (x - 40, 680)], fill=(255, 255, 255, 42), width=10)
        for y in range(240, 700, 82):
            d.line([(64, y), (688, y - 30)], fill=(255, 255, 255, 42), width=10)
        pins = [(170, 300), (330, 250), (500, 330), (250, 500), (450, 540), (600, 470)]
        for i, (x, y) in enumerate(pins):
            r = 24 + int(5 * math.sin(t * 6 + i))
            d.ellipse([x - r, y - r - 18, x + r, y + r - 18], fill=hx(ACCENT if i % 2 == 0 else ACCENT2), outline=(255, 255, 255), width=3)
            d.polygon([(x - 13, y + 2), (x + 13, y + 2), (x, y + 34)], fill=hx(ACCENT if i % 2 == 0 else ACCENT2))
            d.ellipse([x - 8, y - 26, x + 8, y - 10], fill=(255, 255, 255))
    for i, (lab, val) in enumerate(CARDS):
        y = 180 + i * 132
        d.rounded_rectangle([732, y, 1152, y + 112], 28, fill=(255, 255, 255, 17), outline=(255, 255, 255, 45))
        d.text((762, y + 18), lab, font=font(19, True), fill=hx(ACCENT))
        d.text((762, y + 48), val, font=font(37, True), fill=(255, 255, 255))
    d.rounded_rectangle([732, 576, 1152, 690], 28, fill=hx(ACCENT) + (46,), outline=hx(ACCENT) + (160,), width=2)
    d.text((762, 600), "127.0.0.1 · offline · EN/PT/ES", font=font(23, True), fill=(255, 255, 255))
    d.text((762, 640), "local & private", font=font(20), fill=(232, 238, 252))
    return img
def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
if __name__ == "__main__":
    main()
