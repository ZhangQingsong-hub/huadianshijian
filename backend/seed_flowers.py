#!/usr/bin/env python3
"""
Generate flower images and output SQL for insertion.
Usage: python seed_flowers.py | mysql -u root -p'@Zhang2006521' huadianshijian
"""
import os
import random
import math
import hashlib
from PIL import Image, ImageDraw, ImageFont

UPLOADS_DIR = os.path.join(os.path.dirname(__file__), 'uploads')
os.makedirs(UPLOADS_DIR, exist_ok=True)

PALETTES = {
    'rose': [(220, 30, 60), (255, 100, 130)],
    'pink': [(255, 150, 180), (255, 210, 230)],
    'white': [(235, 235, 245), (252, 252, 255)],
    'carnation': [(255, 140, 160), (255, 190, 205)],
    'sunflower': [(255, 200, 50), (255, 235, 140)],
    'lily': [(225, 225, 240), (248, 248, 255)],
    'tulip': [(160, 100, 200), (200, 155, 230)],
    'preserved': [(180, 130, 150), (220, 180, 205)],
    'korean': [(150, 200, 180), (205, 240, 225)],
    'mixed': [(220, 180, 100), (250, 215, 145)],
    'basket': [(200, 50, 50), (240, 105, 105)],
    'business': [(60, 60, 120), (110, 110, 185)],
    'french': [(180, 140, 180), (220, 180, 225)],
    'luxury': [(80, 30, 60), (145, 65, 105)],
    'festival': [(220, 100, 50), (250, 160, 110)],
    'music': [(130, 160, 200), (185, 210, 240)],
    'frame': [(200, 180, 160), (230, 215, 195)],
    'default': [(255, 180, 200), (255, 225, 238)],
}

# Try to find a font
FONT = None
for fp in ['C:/Windows/Fonts/msyh.ttc', 'C:/Windows/Fonts/simhei.ttf',
            'C:/Windows/Fonts/arial.ttf']:
    if os.path.exists(fp):
        try:
            FONT = ImageFont.truetype(fp, 22)
            break
        except:
            pass

def make_hash(name):
    return hashlib.md5(name.encode()).hexdigest()[:8]

def generate_image(filename, name, palette_key='default'):
    width, height = 400, 400
    palette = PALETTES.get(palette_key, PALETTES['default'])
    color1, color2 = palette

    img = Image.new('RGB', (width, height), color1)
    draw = ImageDraw.Draw(img)

    # Radial concentric circles
    for i in range(30):
        r = 200 - i * 6
        if r < 10: break
        ratio = i / 30
        c = tuple(int(a + (b - a) * ratio) for a, b in zip(color1, color2))
        x, y = width // 2, height // 2 + int(30 * (i % 3 - 1))
        draw.ellipse([x - r, y - r, x + r, y + r], fill=c)

    # Outer petals
    cx, cy = width // 2, height // 2
    for j in range(8):
        angle = j * 45
        px = cx + int(60 * math.cos(math.radians(angle)))
        py = cy + int(60 * math.sin(math.radians(angle)))
        lighter = tuple(min(255, c + 40) for c in color2)
        draw.ellipse([px - 40, py - 40, px + 40, py + 40], fill=lighter)

    # Center
    center_color = tuple(max(0, c - 35) for c in color1)
    draw.ellipse([cx - 30, cy - 30, cx + 30, cy + 30], fill=center_color)

    # Text
    if FONT:
        short = name[:8]
        bbox = draw.textbbox((0, 0), short, font=FONT)
        tw = bbox[2] - bbox[0]
        tx = (width - tw) // 2
        ty = height - 48
        # Shadow
        draw.text((tx + 1, ty + 1), short, fill=(0, 0, 0), font=FONT)
        draw.text((tx, ty), short, fill=(255, 255, 255), font=FONT)

    filepath = os.path.join(UPLOADS_DIR, filename)
    img.save(filepath, 'JPEG', quality=85)
    return f'/uploads/{filename}'

# Category IDs (from database):
CATS = {
    # 爱情鲜花(29)
    '红玫瑰花束': 35,
    '粉玫瑰花束': 36,
    '白玫瑰花束': 37,
    # 感恩祝福(30)
    '康乃馨花篮': 38,
    '向日葵花束': 39,
    '百合花束': 40,
    # 庆祝道贺(31)
    '郁金香花束': 41,
    '混搭花束': 50,
    '香槟玫瑰花束': 51,
    # 永生花礼(32)
    '永生玫瑰花盒': 43,
    '永生花相框': 52,
    '永生花音乐盒': 53,
    # 精致花束(33)
    '韩式小清新花束': 45,
    '法式田园花束': 54,
    '轻奢设计师花束': 55,
    # 开业花篮(34)
    '开业庆典花篮': 47,
    '商务花篮': 48,
    '节日大花篮': 56,
}

# Flowers to create (only if not already present with >=3 per category)
# (name, cat_name, price, meaning, palette)
FLOWERS = [
    # --- 粉玫瑰花束(36): has 1, need 2 ---
    ('粉玫瑰满天星花束', '粉玫瑰花束', 269, '满天的星辰，只为衬托你的美', 'pink'),
    ('粉玫瑰礼盒套装', '粉玫瑰花束', 329, '精心包装的粉色心意', 'pink'),
    # --- 白玫瑰花束(37): has 1, need 2 ---
    ('白玫瑰百合花束', '白玫瑰花束', 359, '纯洁与高雅的完美结合', 'white'),
    ('白玫瑰满天星花束', '白玫瑰花束', 299, '简约纯白，爱意无限', 'white'),
    # --- 康乃馨花篮(38): has 1, need 2 ---
    ('粉色康乃馨花束', '康乃馨花篮', 199, '感恩有您，永远美丽', 'carnation'),
    ('康乃馨满天星礼盒', '康乃馨花篮', 239, '温馨祝福，满满心意', 'carnation'),
    # --- 向日葵花束(39): has 1, need 2 ---
    ('向日葵百合混搭花束', '向日葵花束', 199, '阳光与纯洁的美好祝愿', 'sunflower'),
    ('向日葵小雏菊花篮', '向日葵花束', 179, '一路向阳，温暖如初', 'sunflower'),
    # --- 百合花束(40): has 1, need 2 ---
    ('白百合玫瑰花束', '百合花束', 289, '百年好合，永结同心', 'lily'),
    ('粉百合康乃馨花束', '百合花束', 269, '温馨祝福，心想事成', 'lily'),
    # --- 郁金香花束(41): has 1, need 2 ---
    ('紫色郁金香礼盒', '郁金香花束', 359, '高贵优雅，永恒的祝福', 'tulip'),
    ('双色郁金香花束', '郁金香花束', 399, '多彩人生，精彩纷呈', 'tulip'),
    # --- 混搭花束(50): NEW, need 3 ---
    ('缤纷混搭花束', '混搭花束', 299, '多彩缤纷，喜悦满满', 'mixed'),
    ('田园风混搭花篮', '混搭花束', 259, '自然的田园气息', 'mixed'),
    ('节日混搭大花束', '混搭花束', 399, '节日庆典的最佳选择', 'mixed'),
    # --- 香槟玫瑰花束(51): NEW, need 3 ---
    ('香槟玫瑰礼盒', '香槟玫瑰花束', 429, '低调奢华，高贵不贵', 'mixed'),
    ('香槟玫瑰满天星', '香槟玫瑰花束', 369, '点点星辰，浪漫温馨', 'mixed'),
    ('香槟玫瑰花篮', '香槟玫瑰花束', 499, '典雅精致，品味之选', 'mixed'),
    # --- 永生玫瑰花盒(43): has 1, need 2 ---
    ('彩虹永生玫瑰花盒', '永生玫瑰花盒', 459, '七彩人生，永不褪色', 'preserved'),
    ('心形永生玫瑰花盒', '永生玫瑰花盒', 399, '将爱封存，永不凋零', 'preserved'),
    # --- 永生花相框(52): NEW, need 3 ---
    ('永生花复古相框', '永生花相框', 299, '定格美好，留住时光', 'frame'),
    ('永生花心形相框', '永生花相框', 339, '框住爱与回忆', 'frame'),
    ('永生花立体相框摆件', '永生花相框', 379, '精致立体，高雅大方', 'frame'),
    # --- 永生花音乐盒(53): NEW, need 3 ---
    ('水晶球永生花音乐盒', '永生花音乐盒', 529, '旋转的音乐，永恒的美丽', 'music'),
    ('旋转木马永生花音乐盒', '永生花音乐盒', 599, '童话般的浪漫', 'music'),
    ('钢琴款永生花音乐盒', '永生花音乐盒', 489, '优雅琴音，花开永久', 'music'),
    # --- 韩式小清新花束(45): has 1, need 2 ---
    ('韩式迷你花束', '韩式小清新花束', 139, '小巧精致，清新自然', 'korean'),
    ('韩式满天星花束', '韩式小清新花束', 179, '唯美简约，韩范十足', 'korean'),
    # --- 法式田园花束(54): NEW, need 3 ---
    ('法式薰衣草花束', '法式田园花束', 289, '普罗旺斯的浪漫气息', 'french'),
    ('法式田园野花束', '法式田园花束', 219, '自然的田园诗意', 'french'),
    ('法式复古玫瑰小花束', '法式田园花束', 259, '法式优雅，复古浪漫', 'french'),
    # --- 轻奢设计师花束(55): NEW, need 3 ---
    ('黑色玫瑰设计师款', '轻奢设计师花束', 599, '个性独特，神秘高贵', 'luxury'),
    ('进口花材高级定制', '轻奢设计师花束', 899, '顶级花艺，专属定制', 'luxury'),
    ('轻奢秘境花园花束', '轻奢设计师花束', 699, '繁花秘境，一束惊艳', 'luxury'),
    # --- 开业庆典花篮(47): has 1, need 2 ---
    ('豪华开业花篮', '开业庆典花篮', 699, '大气磅礴，开业大吉', 'basket'),
    ('中式复古开业花篮', '开业庆典花篮', 799, '传统韵味，红红火火', 'basket'),
    # --- 商务花篮(48): has 1, need 2 ---
    ('商务高脚花篮', '商务花篮', 899, '高端商务，气度不凡', 'business'),
    ('商务前台花篮', '商务花篮', 599, '精致典雅，企业形象', 'business'),
    # --- 节日大花篮(56): NEW, need 3 ---
    ('春节喜庆大花篮', '节日大花篮', 999, '红红火火过大年', 'festival'),
    ('中秋团圆花篮', '节日大花篮', 699, '花好月圆人团圆', 'festival'),
    ('元宵灯笼花篮', '节日大花篮', 599, '张灯结彩，喜气洋洋', 'festival'),
]

def main():
    # Check existing flowers
    import subprocess
    existing = set()
    try:
        result = subprocess.run(
            ['mysql', '-u', 'root', '-p@Zhang2006521', 'huadianshijian', '-N', '-e',
             'SELECT name FROM flowers;'],
            capture_output=True, text=True
        )
        for line in result.stdout.strip().split('\n'):
            if line.strip():
                existing.add(line.strip())
    except:
        pass

    sql_statements = []
    img_count = 0
    flower_count = 0

    for fname, cat_name, price, meaning, pal in FLOWERS:
        if fname in existing:
            print(f"-- SKIP (exists): {fname}", flush=True)
            continue

        cat_id = CATS.get(cat_name)
        if not cat_id:
            print(f"-- ERROR: Unknown category '{cat_name}'", flush=True)
            continue

        # Generate image
        safe = fname.replace(' ', '').replace('（','').replace('）','').replace('(','').replace(')','')
        safe = ''.join(c for c in safe if c.isalnum() or c in '_-')
        filename = f"f_{cat_id}_{make_hash(fname)}_{safe[:15]}.jpg"
        img_url = generate_image(filename, fname, pal)
        img_count += 1

        stock = random.randint(30, 150)
        sales = random.randint(0, 50)
        rec = 1 if random.random() < 0.3 else 0

        # Escape single quotes for SQL
        escaped_name = fname.replace("'", "\\'")
        escaped_meaning = meaning.replace("'", "\\'")

        sql = (f"INSERT INTO flowers "
               f"(name, category_id, main_image, price, meaning, stock, sales_count, status, is_recommended, created_at, updated_at) "
               f"VALUES ('{escaped_name}', {cat_id}, '{img_url}', {price}, '{escaped_meaning}', {stock}, {sales}, 1, {rec}, NOW(), NOW());")
        sql_statements.append(sql)
        flower_count += 1
        print(f"OK: {fname} -> {img_url}", flush=True)

    # Output SQL
    print(f"\n-- {flower_count} flowers, {img_count} images generated", flush=True)
    for s in sql_statements:
        print(s)

if __name__ == '__main__':
    main()
