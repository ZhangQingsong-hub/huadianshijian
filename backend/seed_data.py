#!/usr/bin/env python3
"""
Seed flower data: ensure each parent category has >=3 children,
each child category has >=3 flowers, and generate placeholder images.
"""
import pymysql
import os
import random
from PIL import Image, ImageDraw, ImageFont
import io
import sys

DB_CONFIG = {
    'host': '127.0.0.1',
    'port': 3306,
    'user': 'root',
    'password': '@Zhang2006521',
    'database': 'huadianshijian',
    'charset': 'utf8mb4',
}

UPLOADS_DIR = os.path.join(os.path.dirname(__file__), 'uploads')
os.makedirs(UPLOADS_DIR, exist_ok=True)

# ============================================================
# Color palettes for different flower types
# ============================================================
PALETTES = {
    'rose': [(220, 30, 60), (255, 100, 130)],       # red
    'pink': [(255, 150, 180), (255, 200, 220)],      # pink
    'white': [(240, 240, 245), (255, 255, 255)],     # white
    'carnation': [(255, 140, 160), (255, 180, 200)],  # carnation pink
    'sunflower': [(255, 200, 50), (255, 230, 120)],   # yellow
    'lily': [(230, 230, 240), (250, 250, 255)],       # white-lily
    'tulip': [(160, 100, 200), (200, 150, 230)],      # purple
    'preserved': [(180, 130, 150), (220, 180, 200)],  # dusty rose
    'korean': [(150, 200, 180), (200, 240, 220)],     # soft green
    'mixed': [(220, 180, 100), (255, 210, 140)],      # champagne
    'basket': [(200, 50, 50), (240, 100, 100)],       # celebration red
    'business': [(60, 60, 120), (100, 100, 180)],     # navy
    'french': [(180, 140, 180), (220, 180, 220)],     # lavender
    'luxury': [(80, 30, 60), (140, 60, 100)],         # burgundy
    'festival': [(220, 100, 50), (255, 160, 100)],    # orange
    'music': [(130, 160, 200), (180, 210, 240)],      # blue
    'frame': [(200, 180, 160), (230, 210, 190)],      # beige
}

def generate_flower_image(filename, name, palette_key='rose'):
    """Generate a simple beautiful placeholder image for a flower."""
    width, height = 400, 400
    palette = PALETTES.get(palette_key, PALETTES['rose'])
    color1, color2 = palette

    # Create gradient background
    img = Image.new('RGB', (width, height), color1)
    draw = ImageDraw.Draw(img)

    # Draw radial-like gradient with circles
    for i in range(30):
        r = 200 - i * 6
        if r < 10:
            break
        ratio = i / 30
        c = tuple(int(a + (b - a) * ratio) for a, b in zip(color1, color2))
        x = width // 2
        y = height // 2 + int(30 * (i % 3 - 1))
        draw.ellipse([x - r, y - r, x + r, y + r], fill=c, outline=None)

    # Add flower-like petal circles
    cx, cy = width // 2, height // 2
    for j in range(8):
        angle = j * 45
        import math
        px = cx + int(60 * math.cos(math.radians(angle)))
        py = cy + int(60 * math.sin(math.radians(angle)))
        lighter = tuple(min(255, c + 40) for c in color2)
        draw.ellipse([px - 40, py - 40, px + 40, py + 40], fill=lighter, outline=None)

    # Center circle
    center_color = tuple(max(0, c - 30) for c in color1)
    draw.ellipse([cx - 30, cy - 30, cx + 30, cy + 30], fill=center_color)

    # Text
    try:
        # Try to use a system font
        font = None
        for font_path in ['C:/Windows/Fonts/msyh.ttc', 'C:/Windows/Fonts/simhei.ttf',
                          'C:/Windows/Fonts/arial.ttf', '/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf']:
            if os.path.exists(font_path):
                font = ImageFont.truetype(font_path, 24)
                break
        if font is None:
            font = ImageFont.load_default()

        # Truncate name if too long
        display_name = name[:6] if len(name) > 6 else name
        bbox = draw.textbbox((0, 0), display_name, font=font)
        tw = bbox[2] - bbox[0]
        text_x = (width - tw) // 2
        text_y = height - 50

        # Text shadow
        draw.text((text_x + 1, text_y + 1), display_name, fill=(0, 0, 0, 80), font=font)
        draw.text((text_x, text_y), display_name, fill=(255, 255, 255), font=font)
    except Exception as e:
        print(f"  Font warning: {e}")

    filepath = os.path.join(UPLOADS_DIR, filename)
    img.save(filepath, 'JPEG', quality=85)
    return f'/uploads/{filename}'

# ============================================================
# Data definitions
# ============================================================

# New child categories to create: (name, parent_id, sort_order)
NEW_CHILDREN = [
    # 庆祝道贺(31) — add 2
    ('混搭花束', 31, 2),
    ('香槟玫瑰花束', 31, 3),
    # 永生花礼(32) — add 2
    ('永生花相框', 32, 2),
    ('永生花音乐盒', 32, 3),
    # 精致花束(33) — add 2
    ('法式田园花束', 33, 2),
    ('轻奢设计师花束', 33, 3),
    # 开业花篮(34) — add 1
    ('节日大花篮', 34, 3),
]

# Flowers to create per child category (need at least 3 per child)
# Format: (name, child_category_id, price, meaning, palette_key)
FLOWER_DATA = {
    # === 爱情鲜花(29) ===
    # 红玫瑰花束(35) — already has 3
    # 粉玫瑰花束(36) — has 1, need 2 more
    36: [
        ('粉玫瑰满天星花束', 269, '满天的星辰，只为衬托你的美', 'pink'),
        ('粉玫瑰礼盒套装', 329, '精心包装的粉色心意', 'pink'),
    ],
    # 白玫瑰花束(37) — has 1, need 2 more
    37: [
        ('白玫瑰百合花束', 359, '纯洁与高雅的完美结合', 'white'),
        ('白玫瑰满天星', 299, '简约纯白，爱意无限', 'white'),
    ],

    # === 感恩祝福(30) ===
    # 康乃馨花篮(38) — has 1, need 2 more
    38: [
        ('粉色康乃馨花束', 199, '感恩有您，永远美丽', 'carnation'),
        ('康乃馨满天星礼盒', 239, '温馨祝福，满满心意', 'carnation'),
    ],
    # 向日葵花束(39) — has 1, need 2 more
    39: [
        ('向日葵百合混搭', 199, '阳光与纯洁的美好祝愿', 'sunflower'),
        ('向日葵小雏菊花篮', 179, '一路向阳，温暖如初', 'sunflower'),
    ],
    # 百合花束(40) — has 1, need 2 more
    40: [
        ('白百合玫瑰花束', 289, '百年好合，永结同心', 'lily'),
        ('粉百合康乃馨花束', 269, '温馨祝福，心想事成', 'lily'),
    ],

    # === 庆祝道贺(31) ===
    # 郁金香花束(41) — has 1, need 2 more
    41: [
        ('紫色郁金香礼盒', 359, '高贵优雅，永恒的祝福', 'tulip'),
        ('双色郁金香花束', 399, '多彩人生，精彩纷呈', 'tulip'),
    ],
    # 混搭花束(NEW) — need 3
    '_混搭花束': [
        ('缤纷混搭花束', 299, '多彩缤纷，喜悦满满', 'mixed'),
        ('田园风混搭花篮', 259, '自然的田园气息', 'mixed'),
        ('节日混搭大花束', 399, '节日庆典的最佳选择', 'mixed'),
    ],
    # 香槟玫瑰花束(NEW) — need 3
    '_香槟玫瑰花束': [
        ('香槟玫瑰礼盒', 429, '低调奢华，高贵不贵', 'mixed'),
        ('香槟玫瑰满天星', 369, '点点星辰，浪漫温馨', 'mixed'),
        ('香槟玫瑰花篮', 499, '典雅精致，品味之选', 'mixed'),
    ],

    # === 永生花礼(32) ===
    # 永生玫瑰花盒(43) — has 1, need 2 more
    43: [
        ('彩虹永生玫瑰花盒', 459, '七彩人生，永不褪色', 'preserved'),
        ('心形永生玫瑰花盒', 399, '将爱封存，永不凋零', 'preserved'),
    ],
    # 永生花相框(NEW) — need 3
    '_永生花相框': [
        ('永生花复古相框', 299, '定格美好，留住时光', 'frame'),
        ('永生花心形相框', 339, '框住爱与回忆', 'frame'),
        ('永生花立体相框摆件', 379, '精致立体，高雅大方', 'frame'),
    ],
    # 永生花音乐盒(NEW) — need 3
    '_永生花音乐盒': [
        ('水晶球永生花音乐盒', 529, '旋转的音乐，永恒的美丽', 'music'),
        ('旋转木马永生花音乐盒', 599, '童话般的浪漫', 'music'),
        ('钢琴款永生花音乐盒', 489, '优雅琴音，花开永久', 'music'),
    ],

    # === 精致花束(33) ===
    # 韩式小清新花束(45) — has 1, need 2 more
    45: [
        ('韩式迷你花束', 139, '小巧精致，清新自然', 'korean'),
        ('韩式满天星花束', 179, '唯美简约，韩范十足', 'korean'),
    ],
    # 法式田园花束(NEW) — need 3
    '_法式田园花束': [
        ('法式薰衣草花束', 289, '普罗旺斯的浪漫气息', 'french'),
        ('法式田园野花束', 219, '自然的田园诗意', 'french'),
        ('法式复古玫瑰小花束', 259, '法式优雅，复古浪漫', 'french'),
    ],
    # 轻奢设计师花束(NEW) — need 3
    '_轻奢设计师花束': [
        ('黑色玫瑰设计师款', 599, '个性独特，神秘高贵', 'luxury'),
        ('进口花材高级定制', 899, '顶级花艺，专属定制', 'luxury'),
        ('轻奢秘境花园花束', 699, '繁花秘境，一束惊艳', 'luxury'),
    ],

    # === 开业花篮(34) ===
    # 开业庆典花篮(47) — has 1, need 2 more
    47: [
        ('豪华开业花篮', 699, '大气磅礴，开业大吉', 'basket'),
        ('中式复古开业花篮', 799, '传统韵味，红红火火', 'basket'),
    ],
    # 商务花篮(48) — has 1, need 2 more
    48: [
        ('商务高脚花篮', 899, '高端商务，气度不凡', 'business'),
        ('商务前台花篮', 599, '精致典雅，企业形象', 'business'),
    ],
    # 节日大花篮(NEW) — need 3
    '_节日大花篮': [
        ('春节喜庆大花篮', 999, '红红火火过大年', 'festival'),
        ('中秋团圆花篮', 699, '花好月圆，人团圆', 'festival'),
        ('元宵灯笼花篮', 599, '张灯结彩，喜气洋洋', 'festival'),
    ],
}

# ============================================================
# Main execution
# ============================================================

def main():
    conn = pymysql.connect(**DB_CONFIG)
    cursor = conn.cursor()

    print("=" * 60)
    print("Flower Data Seeder")
    print("=" * 60)

    # 1. Clean up bad data
    print("\n[1] Cleaning bad data...")
    cursor.execute("DELETE FROM categories WHERE id = 49 AND name = '33'")
    if cursor.rowcount:
        print("  Deleted bad category id=49")
    conn.commit()

    # 2. Create missing child categories
    print("\n[2] Creating missing child categories...")
    new_child_ids = {}  # name -> id mapping
    for name, parent_id, sort_order in NEW_CHILDREN:
        cursor.execute("SELECT id FROM categories WHERE name = %s AND parent_id = %s", (name, parent_id))
        existing = cursor.fetchone()
        if existing:
            print(f"  SKIP: {name} (already exists, id={existing[0]})")
            new_child_ids[name] = existing[0]
        else:
            cursor.execute(
                "INSERT INTO categories (name, parent_id, sort_order, created_at, updated_at) VALUES (%s, %s, %s, NOW(), NOW())",
                (name, parent_id, sort_order)
            )
            new_id = cursor.lastrowid
            print(f"  CREATED: {name} (id={new_id}, parent={parent_id})")
            new_child_ids[name] = new_id
    conn.commit()

    # 3. Create flowers for each child category
    print("\n[3] Creating flowers...")
    total_created = 0
    images_generated = 0

    for cat_key, flower_list in FLOWER_DATA.items():
        # Resolve category ID
        if isinstance(cat_key, int):
            cat_id = cat_key
            cat_name = None
        else:
            # String key like '_混搭花束'
            name = cat_key.lstrip('_')
            cat_id = new_child_ids.get(name)
            cat_name = name
            if not cat_id:
                # Try to look up by name
                cursor.execute("SELECT id FROM categories WHERE name = %s", (name,))
                row = cursor.fetchone()
                if row:
                    cat_id = row[0]
                else:
                    print(f"  WARNING: Cannot find category '{name}', skipping")
                    continue

        if not cat_name:
            cursor.execute("SELECT name FROM categories WHERE id = %s", (cat_id,))
            row = cursor.fetchone()
            cat_name = row[0] if row else f'cat_{cat_id}'

        # Check how many flowers already exist
        cursor.execute("SELECT COUNT(*) FROM flowers WHERE category_id = %s", (cat_id,))
        existing_count = cursor.fetchone()[0]
        needed = max(0, 3 - existing_count)

        if needed == 0:
            print(f"  SKIP: {cat_name} already has {existing_count} flowers")
            continue

        # Create only as many as we defined
        to_create = flower_list[:needed]
        for fname, price, meaning, palette_key in to_create:
            # Check if flower already exists
            cursor.execute("SELECT id FROM flowers WHERE name = %s", (fname,))
            if cursor.fetchone():
                print(f"    SKIP: {fname} (already exists)")
                continue

            # Generate image
            safe_filename = fname.replace(' ', '_').replace('（', '').replace('）', '').replace('(', '').replace(')', '')
            safe_filename = ''.join(c for c in safe_filename if c.isalnum() or c in '_-')
            safe_filename = f"flower_{cat_id}_{safe_filename[:30]}.jpg"

            image_url = generate_flower_image(safe_filename, fname, palette_key)
            images_generated += 1

            # Insert flower
            cursor.execute(
                """INSERT INTO flowers
                   (name, category_id, main_image, price, meaning, stock, sales_count, status, is_recommended, created_at, updated_at)
                   VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, NOW(), NOW())""",
                (fname, cat_id, image_url, price, meaning,
                 random.randint(30, 150),  # stock
                 random.randint(0, 50),    # sales_count
                 1,                        # status
                 1 if random.random() < 0.3 else 0)  # ~30% recommended
            )
            total_created += 1
            print(f"    CREATED: {fname} (¥{price}) [{image_url}]")

        conn.commit()

    # 4. Fix existing flowers that have absolute URLs or old image paths
    print("\n[4] Fixing existing flower images...")
    cursor.execute("SELECT id, name, main_image FROM flowers WHERE main_image NOT LIKE '/uploads/%' OR main_image LIKE 'http://%'")
    bad_images = cursor.fetchall()
    for fid, fname, img in bad_images:
        if not img or img.startswith('http://') or img.startswith('/static/'):
            safe_name = ''.join(c for c in fname if c.isalnum() or c in '_-')[:30]
            filename = f"flower_fix_{fid}_{safe_name}.jpg"
            new_url = generate_flower_image(filename, fname, 'rose')
            cursor.execute("UPDATE flowers SET main_image = %s WHERE id = %s", (new_url, fid))
            images_generated += 1
            print(f"  FIXED: {fname} -> {new_url}")
    conn.commit()

    # 5. Summary
    print("\n" + "=" * 60)
    print("SUMMARY")
    print("=" * 60)

    cursor.execute("SELECT COUNT(*) FROM categories WHERE parent_id IS NULL AND name != '33'")
    parents = cursor.fetchone()[0]
    print(f"  Parent categories: {parents}")

    cursor.execute("SELECT COUNT(*) FROM categories WHERE parent_id IS NOT NULL")
    children = cursor.fetchone()[0]
    print(f"  Child categories:  {children}")

    cursor.execute("SELECT COUNT(*) FROM flowers WHERE status = 1")
    total_flowers = cursor.fetchone()[0]
    print(f"  Total flowers:     {total_flowers}")
    print(f"  Images generated:  {images_generated}")
    print(f"  Flowers created:   {total_created}")

    # Verify: each parent has >= 3 children
    print("\n[Verification]")
    cursor.execute("""
        SELECT p.name, COUNT(c.id) AS kids
        FROM categories p
        LEFT JOIN categories c ON c.parent_id = p.id
        WHERE p.parent_id IS NULL
        GROUP BY p.id, p.name
    """)
    for row in cursor.fetchall():
        status = "✓" if row[1] >= 3 else "✗ NEED MORE"
        print(f"  {row[0]}: {row[1]} children {status}")

    # Verify: each child has >= 3 flowers
    cursor.execute("""
        SELECT c.name, COUNT(f.id) AS blooms
        FROM categories c
        LEFT JOIN flowers f ON f.category_id = c.id AND f.status = 1
        WHERE c.parent_id IS NOT NULL
        GROUP BY c.id, c.name
        ORDER BY c.parent_id, c.sort_order
    """)
    for row in cursor.fetchall():
        status = "✓" if row[1] >= 3 else f"✗ ({row[1]}/3)"
        print(f"  {row[0]}: {row[1]} flowers {status}")

    cursor.close()
    conn.close()
    print("\nDone!")

if __name__ == '__main__':
    main()
