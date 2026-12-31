#!/usr/bin/env python3
"""Generate crisp anti-aliased PNG launcher icons for Fúria de Esparta."""
import math
from pathlib import Path
from PIL import Image, ImageDraw

BASE = Path(__file__).resolve().parent / "res"
DENSITIES = {
    "mipmap-mdpi": 48,
    "mipmap-hdpi": 72,
    "mipmap-xhdpi": 96,
    "mipmap-xxhdpi": 144,
    "mipmap-xxxhdpi": 192,
}

def render_icon(size: int, round_mask: bool) -> Image.Image:
    # Supersample 4x for ultra-crisp anti-aliased edges
    ss = size * 4
    img = Image.new("RGBA", (ss, ss), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    c = ss / 2

    # Background shape (rounded square or circle)
    bg_outer = (26, 12, 8, 255)
    if round_mask:
        d.ellipse([0, 0, ss - 1, ss - 1], fill=bg_outer)
    else:
        r = int(ss * 0.22)
        d.rounded_rectangle([0, 0, ss - 1, ss - 1], radius=r, fill=bg_outer)

    # Crimson radial shield base
    for step, col in [
        (0.45, (74, 18, 10, 255)),
        (0.40, (125, 25, 12, 255)),
        (0.32, (148, 34, 16, 255)),
    ]:
        rad = ss * step
        d.ellipse([c - rad, c - rad, c + rad, c + rad], fill=col)

    # Golden shield border ring
    rim_r = ss * 0.39
    rim_w = max(2, int(ss * 0.055))
    d.ellipse([c - rim_r, c - rim_r, c + rim_r, c + rim_r], outline=(245, 184, 61, 255), width=rim_w)

    # Inner dark bronze accent ring
    in_r = ss * 0.35
    d.ellipse([c - in_r, c - in_r, c + in_r, c + in_r], outline=(92, 32, 10, 220), width=max(1, int(ss * 0.015)))

    # Crossed fiery blades behind Lambda
    def blade(flip: int):
        pts = [
            (c + flip * ss * 0.24, ss * 0.72),
            (c + flip * ss * 0.14, ss * 0.56),
            (c - flip * ss * 0.02, ss * 0.40),
            (c - flip * ss * 0.22, ss * 0.25),
            (c - flip * ss * 0.16, ss * 0.35),
            (c + flip * ss * 0.00, ss * 0.50),
            (c + flip * ss * 0.14, ss * 0.65),
        ]
        fill_col = (255, 110, 34, 255) if flip == -1 else (218, 52, 22, 255)
        d.polygon(pts, fill=fill_col, outline=(255, 224, 140, 255))

    blade(-1)
    blade(1)

    # Golden Spartan Lambda
    lam_pts = [
        (c, ss * 0.23),
        (c + ss * 0.22, ss * 0.76),
        (c + ss * 0.10, ss * 0.76),
        (c, ss * 0.48),
        (c - ss * 0.10, ss * 0.76),
        (c - ss * 0.22, ss * 0.76),
    ]
    # Dark shadow beneath Lambda
    sh_off = ss * 0.02
    d.polygon([(x, y + sh_off) for x, y in lam_pts], fill=(42, 12, 6, 200))
    d.polygon(lam_pts, fill=(255, 228, 144, 255), outline=(92, 34, 8, 255))
    # Bright inner bevel highlight on Lambda apex
    d.polygon([
        (c, ss * 0.30),
        (c + ss * 0.055, ss * 0.44),
        (c - ss * 0.055, ss * 0.44),
    ], fill=(255, 140, 44, 255))

    # Top notch rivets on shield rim
    for deg in (0, 90, 180, 270):
        a = math.radians(deg)
        rx = c + math.cos(a) * rim_r
        ry = c + math.sin(a) * rim_r
        rr = ss * 0.022
        d.ellipse([rx - rr, ry - rr, rx + rr, ry + rr], fill=(255, 240, 178, 255))

    return img.resize((size, size), Image.Resampling.LANCZOS)

def main():
    for folder, px in DENSITIES.items():
        out_dir = BASE / folder
        out_dir.mkdir(parents=True, exist_ok=True)
        render_icon(px, False).save(out_dir / "ic_launcher.png")
        render_icon(px, True).save(out_dir / "ic_launcher_round.png")
    print("ICONS_GENERATED", len(DENSITIES) * 2)

if __name__ == "__main__":
    main()
