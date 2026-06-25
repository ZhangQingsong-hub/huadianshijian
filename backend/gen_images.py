#!/usr/bin/env python3
"""Generate placeholder flower images for all flowers in the database."""
import os
import random
import math
from PIL import Image, ImageDraw, ImageFont

UPLOADS_DIR = os.path.join(os.path.dirname(__file__), 'uploads')
os.makedirs(UPLOADS_DIR, exist_ok=True)

PALETTES = {
    'rose': [(220, 30, 60), (255, 100, 130)],
    'pink': [(255, 150, 180), (255, 200, 220)],
    'white': [(240, 240, 245), (255, 255, 255)],
    'carnation': [(255, 140, 160), (255, 180, 200)],
    'sunflower': [(255, 200, 50), (255, 230, 120)],
    'lily': [(230, 230, 240), (250, 250, 255)],
    'tulip': [(160, 100, 200), (200, 150, 230)],
    'preserved': [(180, 130, 150), (220, 180, 200)],
    'korean': [(150, 200, 180), (200, 240, 220)],
    'mixed': [(220, 180, 100), (255, 210, 140)],
    'basket': [(200, 50, 50), (240, 100, 100)],
    'business': [(60, 60, 120), (100, 100, 180)],
    'french': [(180, 140, 180), (220, 180, 220)],
    'luxury': [(80, 30, 60), (140, 60, 100)],
    'festival': [(220, 100, 50), (255, 160, 100)],
    'music': [(130, 160, 200), (180, 210, 240)],
    'frame': [(200, 180, 160), (230, 210, 190)],
    'default': [(255, 180, 200), (255, 220, 235)],
}

def generate_image(filename, name, palette_key='default'):
    width, height = 400, 400
    palette = PALETTES.get(palette_key, PALETTES['default'])
    color1, color2 = palette

    img = Image.new('RGB', (width, height), color1)
    draw = ImageDraw.Draw(img)

    # Radial gradient effect
    for i in range(30):
        r = 200 - i * 6
        if r < 10: break
        ratio = i / 30
        c = tuple(int(a + (b - a) * ratio) for a, b in zip(color1, color2))
        x, y = width // 2, height // 2 + int(30 * (i % 3 - 1))
        draw.ellipse([x - r, y - r, x + r, y + r], fill=c)

    # Petal circles
    cx, cy = width // 2, height // 2
    for j in range(8):
        angle = j * 45
        px = cx + int(60 * math.cos(math.radians(angle)))
        py = cy + int(60 * math.sin(math.radians(angle)))
        lighter = tuple(min(255, c + 40) for c in color2)
        draw.ellipse([px - 40, py - 40, px + 40, py + 40], fill=lighter)

    # Center
    center_color = tuple(max(0, c - 30) for c in color1)
    draw.ellipse([cx - 30, cy - 30, cx + 30, cy + 30], fill=center_color)

    # Text label
    try:
        font = None
        for fp in ['C:/Windows/Fonts/msyh.ttc', 'C:/Windows/Fonts/simhei.ttf',
                    'C:/Windows/Fonts/arial.ttf']:
            if os.path.exists(fp):
                font = ImageFont.truetype(fp, 24)
                break
        if font is None:
            font = ImageFont.load_default()

        short = name[:6] if len(name) > 6 else name
        bbox = draw.textbbox((0, 0), short, font=font)
        tw = bbox[2] - bbox[0]
        tx = (width - tw) // 2
        ty = height - 50
        draw.text((tx + 1, ty + 1), short, fill=(0, 0, 0, 80), font=font)
        draw.text((tx, ty), short, fill=(255, 255, 255), font=font)
    except:
        pass

    filepath = os.path.join(UPLOADS_DIR, filename)
    img.save(filepath, 'JPEG', quality=85)
    return f'/uploads/{filename}'

# Generate images for all flowers (called from SQL script or standalone)
if __name__ == '__main__':
    import sys
    if len(sys.argv) >= 2:
        # Usage: python gen_images.py "flower_name" "filename.jpg" "palette"
        name = sys.argv[1]
        fname = sys.argv[2]
        pal = sys.argv[3] if len(sys.argv) > 3 else 'default'
        url = generate_image(fname, name, pal)
        print(url)
    else:
        print("Usage: python gen_images.py <name> <filename> [palette]")
