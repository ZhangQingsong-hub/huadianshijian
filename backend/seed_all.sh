#!/bin/bash
# Comprehensive seed script: categories + flowers + images
set -e

MYSQL="mysql -u root -p@Zhang2006521 huadianshijian"
PYTHON="python gen_images.py"
cd "$(dirname "$0")"

echo "========================================"
echo "  Flower Data Seeder"
echo "========================================"

# ---- 1. Clean bad data ----
echo ""
echo "[1] Cleaning bad data..."
$MYSQL -e "DELETE FROM categories WHERE id = 49 AND name = '33';" 2>/dev/null
echo "  Done."

# ---- 2. Create missing child categories ----
echo ""
echo "[2] Creating missing child categories..."

declare -A NEW_CATS
insert_cat() {
  local name="$1" parent="$2" sort="$3"
  local exists=$($MYSQL -N -e "SELECT id FROM categories WHERE name = '$name' AND parent_id = $parent;" 2>/dev/null)
  if [ -n "$exists" ]; then
    echo "  SKIP: $name (id=$exists)"
    echo "$exists"
  else
    $MYSQL -e "INSERT INTO categories (name, parent_id, sort_order, created_at, updated_at) VALUES ('$name', $parent, $sort, NOW(), NOW());" 2>/dev/null
    local new_id=$($MYSQL -N -e "SELECT LAST_INSERT_ID();" 2>/dev/null)
    echo "  CREATED: $name (id=$new_id)"
    echo "$new_id"
  fi
}

# 庆祝道贺(31): add 2 more children (has 1: 郁金香花束 41)
CAT_HUNHE=$(insert_cat "混搭花束" 31 2)
CAT_XIANGBIN=$(insert_cat "香槟玫瑰花束" 31 3)

# 永生花礼(32): add 2 more children (has 1: 永生玫瑰花盒 43)
CAT_XIANGKUANG=$(insert_cat "永生花相框" 32 2)
CAT_YINYUEHE=$(insert_cat "永生花音乐盒" 32 3)

# 精致花束(33): add 2 more children (has 1: 韩式小清新花束 45)
CAT_FASHI=$(insert_cat "法式田园花束" 33 2)
CAT_QINGSHE=$(insert_cat "轻奢设计师花束" 33 3)

# 开业花篮(34): add 1 more child (has 2)
CAT_JIERI=$(insert_cat "节日大花篮" 34 3)

# ---- 3. Create flowers and generate images ----
echo ""
echo "[3] Creating flowers and generating images..."

gen_img() {
  local name="$1" pal="$2"
  local fname="flower_$(echo "$name" | md5sum | cut -c1-8).jpg"
  local url=$($PYTHON "$name" "$fname" "$pal" 2>/dev/null)
  echo "$url"
}

add_flower() {
  local name="$1" cat_id="$2" price="$3" meaning="$4" pal="$5"
  # Check if exists
  local exists=$($MYSQL -N -e "SELECT id FROM flowers WHERE name = '$name';" 2>/dev/null)
  if [ -n "$exists" ]; then
    echo "    SKIP: $name (exists)"
    return
  fi
  local img=$(gen_img "$name" "$pal")
  local stock=$((RANDOM % 150 + 30))
  local sales=$((RANDOM % 50))
  local rec=0
  [ $((RANDOM % 10)) -lt 3 ] && rec=1
  $MYSQL -e "INSERT INTO flowers (name, category_id, main_image, price, meaning, stock, sales_count, status, is_recommended, created_at, updated_at) VALUES ('$name', $cat_id, '$img', $price, '$meaning', $stock, $sales, 1, $rec, NOW(), NOW());" 2>/dev/null
  echo "    CREATED: $name (¥$price)"
}

# --- 爱情鲜花(29) ---
# 红玫瑰花束(35) — already 3 ✓
# 粉玫瑰花束(36) — has 1, need 2
add_flower "粉玫瑰满天星花束" 36 269 "满天的星辰，只为衬托你的美" "pink"
add_flower "粉玫瑰礼盒套装" 36 329 "精心包装的粉色心意" "pink"
# 白玫瑰花束(37) — has 1, need 2
add_flower "白玫瑰百合花束" 37 359 "纯洁与高雅的完美结合" "white"
add_flower "白玫瑰满天星花束" 37 299 "简约纯白，爱意无限" "white"

# --- 感恩祝福(30) ---
# 康乃馨花篮(38) — has 1, need 2
add_flower "粉色康乃馨花束" 38 199 "感恩有您，永远美丽" "carnation"
add_flower "康乃馨满天星礼盒" 38 239 "温馨祝福，满满心意" "carnation"
# 向日葵花束(39) — has 1, need 2
add_flower "向日葵百合混搭花束" 39 199 "阳光与纯洁的美好祝愿" "sunflower"
add_flower "向日葵小雏菊花篮" 39 179 "一路向阳，温暖如初" "sunflower"
# 百合花束(40) — has 1, need 2
add_flower "白百合玫瑰花束" 40 289 "百年好合，永结同心" "lily"
add_flower "粉百合康乃馨花束" 40 269 "温馨祝福，心想事成" "lily"

# --- 庆祝道贺(31) ---
# 郁金香花束(41) — has 1, need 2
add_flower "紫色郁金香礼盒" 41 359 "高贵优雅，永恒的祝福" "tulip"
add_flower "双色郁金香花束" 41 399 "多彩人生，精彩纷呈" "tulip"
# 混搭花束(NEW) — need 3
add_flower "缤纷混搭花束" $CAT_HUNHE 299 "多彩缤纷，喜悦满满" "mixed"
add_flower "田园风混搭花篮" $CAT_HUNHE 259 "自然的田园气息" "mixed"
add_flower "节日混搭大花束" $CAT_HUNHE 399 "节日庆典的最佳选择" "mixed"
# 香槟玫瑰花束(NEW) — need 3
add_flower "香槟玫瑰礼盒" $CAT_XIANGBIN 429 "低调奢华，高贵不贵" "mixed"
add_flower "香槟玫瑰满天星" $CAT_XIANGBIN 369 "点点星辰，浪漫温馨" "mixed"
add_flower "香槟玫瑰花篮" $CAT_XIANGBIN 499 "典雅精致，品味之选" "mixed"

# --- 永生花礼(32) ---
# 永生玫瑰花盒(43) — has 1, need 2
add_flower "彩虹永生玫瑰花盒" 43 459 "七彩人生，永不褪色" "preserved"
add_flower "心形永生玫瑰花盒" 43 399 "将爱封存，永不凋零" "preserved"
# 永生花相框(NEW) — need 3
add_flower "永生花复古相框" $CAT_XIANGKUANG 299 "定格美好，留住时光" "frame"
add_flower "永生花心形相框" $CAT_XIANGKUANG 339 "框住爱与回忆" "frame"
add_flower "永生花立体相框摆件" $CAT_XIANGKUANG 379 "精致立体，高雅大方" "frame"
# 永生花音乐盒(NEW) — need 3
add_flower "水晶球永生花音乐盒" $CAT_YINYUEHE 529 "旋转的音乐，永恒的美丽" "music"
add_flower "旋转木马永生花音乐盒" $CAT_YINYUEHE 599 "童话般的浪漫" "music"
add_flower "钢琴款永生花音乐盒" $CAT_YINYUEHE 489 "优雅琴音，花开永久" "music"

# --- 精致花束(33) ---
# 韩式小清新花束(45) — has 1, need 2
add_flower "韩式迷你花束" 45 139 "小巧精致，清新自然" "korean"
add_flower "韩式满天星花束" 45 179 "唯美简约，韩范十足" "korean"
# 法式田园花束(NEW) — need 3
add_flower "法式薰衣草花束" $CAT_FASHI 289 "普罗旺斯的浪漫气息" "french"
add_flower "法式田园野花束" $CAT_FASHI 219 "自然的田园诗意" "french"
add_flower "法式复古玫瑰小花束" $CAT_FASHI 259 "法式优雅，复古浪漫" "french"
# 轻奢设计师花束(NEW) — need 3
add_flower "黑色玫瑰设计师款" $CAT_QINGSHE 599 "个性独特，神秘高贵" "luxury"
add_flower "进口花材高级定制" $CAT_QINGSHE 899 "顶级花艺，专属定制" "luxury"
add_flower "轻奢秘境花园花束" $CAT_QINGSHE 699 "繁花秘境，一束惊艳" "luxury"

# --- 开业花篮(34) ---
# 开业庆典花篮(47) — has 1, need 2
add_flower "豪华开业花篮" 47 699 "大气磅礴，开业大吉" "basket"
add_flower "中式复古开业花篮" 47 799 "传统韵味，红红火火" "basket"
# 商务花篮(48) — has 1, need 2
add_flower "商务高脚花篮" 48 899 "高端商务，气度不凡" "business"
add_flower "商务前台花篮" 48 599 "精致典雅，企业形象" "business"
# 节日大花篮(NEW) — need 3
add_flower "春节喜庆大花篮" $CAT_JIERI 999 "红红火火过大年" "festival"
add_flower "中秋团圆花篮" $CAT_JIERI 699 "花好月圆人团圆" "festival"
add_flower "元宵灯笼花篮" $CAT_JIERI 599 "张灯结彩，喜气洋洋" "festival"

# ---- 4. Fix existing flower images ----
echo ""
echo "[4] Fixing existing flower images..."

$MYSQL -N -e "SELECT id, name FROM flowers WHERE main_image NOT LIKE '/uploads/%' OR main_image LIKE 'http://%' OR main_image LIKE '/static/%' OR main_image IS NULL OR main_image = '';" 2>/dev/null | while IFS=$'\t' read -r fid fname; do
  safe=$(echo "$fname" | tr ' ' '_' | cut -c1-20)
  fname_img="flower_fix_${fid}_${safe}.jpg"
  url=$($PYTHON "$fname" "$fname_img" "default" 2>/dev/null)
  $MYSQL -e "UPDATE flowers SET main_image = '$url' WHERE id = $fid;" 2>/dev/null
  echo "  FIXED: $fname -> $url"
done

# ---- 5. Summary ----
echo ""
echo "========================================"
echo "  SUMMARY"
echo "========================================"

echo "Parent categories:"
$MYSQL -t -e "SELECT p.name, COUNT(c.id) AS children FROM categories p LEFT JOIN categories c ON c.parent_id = p.id WHERE p.parent_id IS NULL GROUP BY p.id, p.name;" 2>/dev/null

echo ""
echo "Child categories (flowers):"
$MYSQL -t -e "SELECT c.name, COUNT(f.id) AS flowers FROM categories c LEFT JOIN flowers f ON f.category_id = c.id AND f.status = 1 WHERE c.parent_id IS NOT NULL GROUP BY c.id, c.name ORDER BY c.parent_id, c.sort_order;" 2>/dev/null

echo ""
echo "Total flowers: $($MYSQL -N -e 'SELECT COUNT(*) FROM flowers WHERE status = 1;' 2>/dev/null)"
echo "Done!"
