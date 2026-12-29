#!/usr/bin/env python3
"""Generate My Sound's black-and-white app icons without external dependencies."""

from pathlib import Path
import struct
import zlib

PUBLIC = Path(__file__).resolve().parents[1] / "public"
BARS = ((272, 208), (392, 388), (512, 568), (632, 388), (752, 208))


def chunk(kind, data):
    return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data))


def render(size, scale=1.0):
    # Four samples per pixel keep the small favicon's edges smooth.
    rows = bytearray()
    radius = 38 * scale
    bars = [(512 + (x - 512) * scale, height * scale) for x, height in BARS]
    for y in range(size):
        rows.append(0)
        for x in range(size):
            covered = 0
            for dy in (0.25, 0.75):
                py = (y + dy) * 1024 / size
                for dx in (0.25, 0.75):
                    px = (x + dx) * 1024 / size
                    for center, height in bars:
                        distance_x = abs(px - center)
                        distance_y = max(abs(py - 512) - (height / 2 - radius), 0)
                        if distance_x * distance_x + distance_y * distance_y <= radius * radius:
                            covered += 1
                            break
            value = round(255 * covered / 4)
            rows.extend((value, value, value))
    header = struct.pack(">IIBBBBB", size, size, 8, 2, 0, 0, 0)
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", header) + chunk(b"IDAT", zlib.compress(rows, 9)) + chunk(b"IEND", b"")


def main():
    for filename, size, scale in (
        ("favicon.png", 64, 1.0),
        ("apple-touch-icon.png", 180, 1.0),
        ("pwa-192.png", 192, 1.0),
        ("pwa-512.png", 512, 1.0),
        ("pwa-maskable-512.png", 512, 0.9),
        ("my-sound-icon-dark.png", 1024, 1.0),
    ):
        (PUBLIC / filename).write_bytes(render(size, scale))
        print(f"Generated {filename} ({size}x{size})")


if __name__ == "__main__":
    main()
