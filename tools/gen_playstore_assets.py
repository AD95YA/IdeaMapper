#!/usr/bin/env python3
"""
Clean-room zero-dependency PNG generator for Mendu: IdeaMapper Google Play Store assets.
Exports:
  - playstore_assets/ic_launcher_512.png (512x512 RGBA app icon)
  - playstore_assets/feature_graphic_1024x500.png (1024x500 RGBA feature graphic)
"""

import math
import os
import struct
import zlib


# Crisp 5x7 uppercase/symbol bitmap glyphs for clean-room typography
GLYPHS = {
    "A": ["01110", "10001", "10001", "11111", "10001", "10001", "10001"],
    "B": ["11110", "10001", "10001", "11110", "10001", "10001", "11110"],
    "C": ["01111", "10000", "10000", "10000", "10000", "10000", "01111"],
    "D": ["11110", "10001", "10001", "10001", "10001", "10001", "11110"],
    "E": ["11111", "10000", "10000", "11110", "10000", "10000", "11111"],
    "F": ["11111", "10000", "10000", "11110", "10000", "10000", "10000"],
    "G": ["01111", "10000", "10000", "10111", "10001", "10001", "01110"],
    "H": ["10001", "10001", "10001", "11111", "10001", "10001", "10001"],
    "I": ["11111", "00100", "00100", "00100", "00100", "00100", "11111"],
    "K": ["10001", "10010", "10100", "11000", "10100", "10010", "10001"],
    "L": ["10000", "10000", "10000", "10000", "10000", "10000", "11111"],
    "M": ["10001", "11011", "10101", "10101", "10001", "10001", "10001"],
    "N": ["10001", "11001", "10101", "10011", "10001", "10001", "10001"],
    "O": ["01110", "10001", "10001", "10001", "10001", "10001", "01110"],
    "P": ["11110", "10001", "10001", "11110", "10000", "10000", "10000"],
    "R": ["11110", "10001", "10001", "11110", "10100", "10010", "10001"],
    "S": ["01111", "10000", "10000", "01110", "00001", "00001", "11110"],
    "T": ["11111", "00100", "00100", "00100", "00100", "00100", "00100"],
    "U": ["10001", "10001", "10001", "10001", "10001", "10001", "01110"],
    "V": ["10001", "10001", "10001", "10001", "10001", "01010", "00100"],
    "W": ["10001", "10001", "10001", "10101", "10101", "11011", "10001"],
    "Y": ["10001", "10001", "01010", "00100", "00100", "00100", "00100"],
    "Z": ["11111", "00001", "00010", "00100", "01000", "10000", "11111"],
    "0": ["01110", "10011", "10101", "10101", "11001", "10001", "01110"],
    "6": ["01110", "10000", "10000", "11110", "10001", "10001", "01110"],
    ":": ["00000", "00100", "00100", "00000", "00100", "00100", "00000"],
    ".": ["00000", "00000", "00000", "00000", "00000", "01100", "01100"],
    "-": ["00000", "00000", "00000", "11111", "00000", "00000", "00000"],
    "•": ["00000", "00000", "01100", "01100", "00000", "00000", "00000"],
    " ": ["00000", "00000", "00000", "00000", "00000", "00000", "00000"],
}


class Canvas:
    def __init__(self, width: int, height: int, bg=(15, 23, 42, 255)):
        self.w = width
        self.h = height
        self.buf = bytearray(bytes(bg) * (width * height))

    def blend_pixel(self, x: int, y: int, r: int, g: int, b: int, a: float):
        if x < 0 or x >= self.w or y < 0 or y >= self.h or a <= 0.0:
            return
        if a > 1.0:
            a = 1.0
        idx = (y * self.w + x) * 4
        inv = 1.0 - a
        self.buf[idx] = int(self.buf[idx] * inv + r * a)
        self.buf[idx + 1] = int(self.buf[idx + 1] * inv + g * a)
        self.buf[idx + 2] = int(self.buf[idx + 2] * inv + b * a)
        self.buf[idx + 3] = max(self.buf[idx + 3], int(255 * a))

    def fill_gradient(self, c1, c2, glow_cx=None, glow_cy=None, glow_r=0.0, glow_col=(56, 189, 248)):
        for y in range(self.h):
            ty = y / max(1, self.h - 1)
            row_r = c1[0] * (1 - ty) + c2[0] * ty
            row_g = c1[1] * (1 - ty) + c2[1] * ty
            row_b = c1[2] * (1 - ty) + c2[2] * ty
            row_off = y * self.w * 4
            for x in range(self.w):
                tx = x / max(1, self.w - 1)
                rr = row_r + 12 * tx
                gg = row_g + 8 * tx
                bb = row_b + 20 * tx
                if glow_cx is not None and glow_r > 0:
                    dx = x - glow_cx
                    dy = y - glow_cy
                    d = math.hypot(dx, dy)
                    if d < glow_r:
                        ga = (1.0 - d / glow_r) ** 2 * 0.28
                        rr = rr * (1 - ga) + glow_col[0] * ga
                        gg = gg * (1 - ga) + glow_col[1] * ga
                        bb = bb * (1 - ga) + glow_col[2] * ga
                idx = row_off + x * 4
                self.buf[idx] = min(255, int(rr))
                self.buf[idx + 1] = min(255, int(gg))
                self.buf[idx + 2] = min(255, int(bb))
                self.buf[idx + 3] = 255

    def draw_circle(self, cx: float, cy: float, radius: float, color, glow: bool = False):
        r, g, b = color[:3]
        max_r = radius + (18.0 if glow else 1.5)
        x0 = max(0, int(cx - max_r))
        x1 = min(self.w - 1, int(cx + max_r + 1))
        y0 = max(0, int(cy - max_r))
        y1 = min(self.h - 1, int(cy + max_r + 1))
        for y in range(y0, y1 + 1):
            dy = y - cy
            for x in range(x0, x1 + 1):
                d = math.hypot(x - cx, dy)
                if d <= radius - 0.5:
                    self.blend_pixel(x, y, r, g, b, 1.0)
                elif d <= radius + 0.8:
                    self.blend_pixel(x, y, r, g, b, max(0.0, (radius + 0.8 - d) / 1.3))
                elif glow and d < max_r:
                    ga = ((max_r - d) / (max_r - radius)) ** 2 * 0.35
                    self.blend_pixel(x, y, r, g, b, ga)

    def draw_ring(self, cx: float, cy: float, radius: float, thickness: float, color, alpha: float = 1.0):
        r, g, b = color[:3]
        half = thickness / 2.0
        outer = radius + half + 1.5
        inner = max(0.0, radius - half - 1.5)
        x0 = max(0, int(cx - outer))
        x1 = min(self.w - 1, int(cx + outer + 1))
        y0 = max(0, int(cy - outer))
        y1 = min(self.h - 1, int(cy + outer + 1))
        for y in range(y0, y1 + 1):
            dy = y - cy
            for x in range(x0, x1 + 1):
                d = math.hypot(x - cx, dy)
                if inner <= d <= outer:
                    dist_to_band = abs(d - radius)
                    if dist_to_band <= half:
                        self.blend_pixel(x, y, r, g, b, alpha)
                    elif dist_to_band <= half + 1.2:
                        self.blend_pixel(x, y, r, g, b, alpha * (half + 1.2 - dist_to_band) / 1.2)

    def draw_line(self, x1: float, y1: float, x2: float, y2: float, thickness: float, color, alpha: float = 0.85):
        r, g, b = color[:3]
        half = thickness / 2.0
        pad = half + 2.0
        min_x = max(0, int(min(x1, x2) - pad))
        max_x = min(self.w - 1, int(max(x1, x2) + pad))
        min_y = max(0, int(min(y1, y2) - pad))
        max_y = min(self.h - 1, int(max(y1, y2) + pad))
        dx, dy = x2 - x1, y2 - y1
        seg_len_sq = dx * dx + dy * dy
        if seg_len_sq == 0:
            return
        for y in range(min_y, max_y + 1):
            for x in range(min_x, max_x + 1):
                t = max(0.0, min(1.0, ((x - x1) * dx + (y - y1) * dy) / seg_len_sq))
                px, py = x1 + t * dx, y1 + t * dy
                d = math.hypot(x - px, y - py)
                if d <= half:
                    self.blend_pixel(x, y, r, g, b, alpha)
                elif d <= half + 1.2:
                    self.blend_pixel(x, y, r, g, b, alpha * (half + 1.2 - d) / 1.2)

    def draw_rounded_rect(self, x: int, y: int, rw: int, rh: int, rad: int, color, alpha: float = 1.0):
        r, g, b = color[:3]
        for py in range(max(0, y), min(self.h, y + rh)):
            for px in range(max(0, x), min(self.w, x + rw)):
                cx = min(max(px, x + rad), x + rw - rad - 1)
                cy = min(max(py, y + rad), y + rh - rad - 1)
                d = math.hypot(px - cx, py - cy)
                if d <= rad:
                    self.blend_pixel(px, py, r, g, b, alpha)
                elif d <= rad + 1.0:
                    self.blend_pixel(px, py, r, g, b, alpha * (rad + 1.0 - d))

    def draw_text(self, x: int, y: int, text: str, scale: int, color, spacing: int = 1):
        r, g, b = color[:3]
        cursor = x
        for ch in text.upper():
            pattern = GLYPHS.get(ch, GLYPHS[" "])
            for gy, row in enumerate(pattern):
                for gx, bit in enumerate(row):
                    if bit == "1":
                        for sy in range(scale):
                            for sx in range(scale):
                                self.blend_pixel(cursor + gx * scale + sx, y + gy * scale + sy, r, g, b, 1.0)
            cursor += (5 + spacing) * scale

    def write_png(self, path: str):
        raw_rows = bytearray()
        stride = self.w * 4
        for y in range(self.h):
            raw_rows.append(0)  # PNG filter type 0 (None)
            start = y * stride
            raw_rows.extend(self.buf[start : start + stride])

        def chunk(tag: bytes, data: bytes) -> bytes:
            return struct.pack("!I", len(data)) + tag + data + struct.pack("!I", zlib.crc32(tag + data) & 0xFFFFFFFF)

        ihdr = struct.pack("!IIBBBBB", self.w, self.h, 8, 6, 0, 0, 0)  # 8-bit RGBA
        idat = zlib.compress(bytes(raw_rows), level=6)
        png_data = b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", ihdr) + chunk(b"IDAT", idat) + chunk(b"IEND", b"")
        with open(path, "wb") as f:
            f.write(png_data)


def generate_icon(out_path: str):
    c = Canvas(512, 512)
    c.fill_gradient((15, 23, 42), (30, 27, 75), glow_cx=256, glow_cy=256, glow_r=260, glow_col=(59, 130, 246))

    cx, cy = 256.0, 256.0
    # Concentric knowledge-graph orbits matching app LevelAccentColor palette
    c.draw_ring(cx, cy, 188, 4.0, (139, 92, 246), 0.45)   # Level 4 Violet
    c.draw_ring(cx, cy, 136, 4.5, (6, 182, 212), 0.65)    # Level 1 Cyan

    nodes = [
        (0.0, 136.0, 28.0, (6, 182, 212)),     # Cyan
        (2.1, 136.0, 24.0, (245, 158, 11)),    # Amber
        (4.2, 136.0, 26.0, (16, 185, 129)),    # Emerald
        (1.05, 188.0, 20.0, (139, 92, 246)),   # Violet
        (3.15, 188.0, 20.0, (244, 63, 94)),    # Rose
        (5.25, 188.0, 22.0, (56, 189, 248)),   # Sky
    ]

    for ang, rad, _, _ in nodes:
        nx = cx + rad * math.cos(ang)
        ny = cy + rad * math.sin(ang)
        c.draw_line(cx, cy, nx, ny, 4.5, (148, 163, 184), 0.7)

    # Secondary link bridging two outer nodes
    nx0, ny0 = cx + 136.0 * math.cos(0.0), cy + 136.0 * math.sin(0.0)
    nx3, ny3 = cx + 188.0 * math.cos(1.05), cy + 188.0 * math.sin(1.05)
    c.draw_line(nx0, ny0, nx3, ny3, 3.0, (167, 139, 250), 0.75)

    for ang, rad, nr, col in nodes:
        nx = cx + rad * math.cos(ang)
        ny = cy + rad * math.sin(ang)
        c.draw_circle(nx, ny, nr, col, glow=True)
        c.draw_circle(nx, ny, nr * 0.42, (255, 255, 255))

    # Central Mind Node
    c.draw_circle(cx, cy, 62.0, (59, 130, 246), glow=True)
    c.draw_ring(cx, cy, 62.0, 4.0, (255, 255, 255), 0.9)
    c.draw_circle(cx, cy, 22.0, (255, 255, 255))

    c.write_png(out_path)


def generate_feature_graphic(out_path: str):
    c = Canvas(1024, 500)
    c.fill_gradient((11, 17, 32), (30, 27, 75), glow_cx=770, glow_cy=250, glow_r=310, glow_col=(59, 130, 246))

    # Right side: Orbital Mind Map Visualization
    cx, cy = 770.0, 250.0
    c.draw_ring(cx, cy, 185, 3.5, (139, 92, 246), 0.4)
    c.draw_ring(cx, cy, 125, 4.0, (6, 182, 212), 0.65)
    c.draw_ring(cx, cy, 72, 2.5, (245, 158, 11), 0.5)

    satellites = [
        (0.2, 125.0, 20.0, (6, 182, 212)),
        (2.3, 125.0, 18.0, (245, 158, 11)),
        (4.3, 125.0, 19.0, (16, 185, 129)),
        (1.25, 185.0, 15.0, (139, 92, 246)),
        (3.4, 185.0, 16.0, (244, 63, 94)),
        (5.4, 185.0, 16.0, (56, 189, 248)),
    ]
    for ang, rad, _, _ in satellites:
        nx = cx + rad * math.cos(ang)
        ny = cy + rad * math.sin(ang)
        c.draw_line(cx, cy, nx, ny, 3.5, (148, 163, 184), 0.7)

    for ang, rad, nr, col in satellites:
        nx = cx + rad * math.cos(ang)
        ny = cy + rad * math.sin(ang)
        c.draw_circle(nx, ny, nr, col, glow=True)
        c.draw_circle(nx, ny, nr * 0.38, (255, 255, 255))

    c.draw_circle(cx, cy, 42.0, (59, 130, 246), glow=True)
    c.draw_ring(cx, cy, 42.0, 3.5, (255, 255, 255), 0.9)
    c.draw_circle(cx, cy, 15.0, (255, 255, 255))

    # Left side: Clean Vector-Style Title & Pillars
    c.draw_rounded_rect(64, 92, 224, 42, 18, (16, 185, 129), 0.22)
    c.draw_text(82, 103, "V0.6 BETA", 3, (52, 211, 153))

    c.draw_text(64, 164, "MENDU:", 7, (148, 163, 184))
    c.draw_text(64, 232, "IDEAMAPPER", 8, (255, 255, 255))

    c.draw_line(64, 314, 480, 314, 3.0, (6, 182, 212), 0.9)

    c.draw_text(64, 342, "MAP THOUGHTS • PRESERVE MEMORIES", 2, (203, 213, 225))
    c.draw_text(64, 376, "OFFLINE-FIRST • ZERO SUBSCRIPTIONS", 2, (56, 189, 248))

    c.write_png(out_path)


def main():
    os.makedirs("playstore_assets", exist_ok=True)
    icon_path = os.path.join("playstore_assets", "ic_launcher_512.png")
    feat_path = os.path.join("playstore_assets", "feature_graphic_1024x500.png")

    generate_icon(icon_path)
    generate_feature_graphic(feat_path)
    print(f"Generated clean-room Play Store assets:\n  - {icon_path}\n  - {feat_path}")


if __name__ == "__main__":
    main()
