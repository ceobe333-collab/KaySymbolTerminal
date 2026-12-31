"""Compile Unicode/CLDR labels and raster previews into the Windows app assets."""
import argparse
import struct
import zlib
import gzip
import json
from pathlib import Path
import re
import xml.etree.ElementTree as ET

from fontTools.ttLib import TTFont
from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "assets"
TILE = 132
GROUPS = {
    "Smileys & Emotion": "faces", "People & Body": "people",
    "Animals & Nature": "nature", "Food & Drink": "food",
    "Travel & Places": "travel", "Activities": "activity",
    "Objects": "objects", "Symbols": "signs", "Flags": "flags",
}

OVERRIDES = {
    "📚": ("书籍", "Books", "书|书本|书堆|图书|读书|阅读|图书馆|book|books|reading|library"),
    "📖": ("打开的书", "Open book", "书本|书|阅读|open book|reading"),
    "🚄": ("高铁", "High-speed train", "高速铁路|高铁|动车|高速列车|火车|列车|train|high speed rail|hsr|bullet train"),
    "🚅": ("子弹头列车", "Bullet train", "新干线|动车|高铁|火车|train|bullet train|shinkansen"),
    "🛫": ("飞机起飞", "Airplane departure", "航班|飞行|起飞|flight|takeoff"),
    "✨": ("闪光", "Sparkles", "闪闪|高光|亮晶晶|星星|sparkle|shine"),
    "🛠️": ("锤子和扳手", "Hammer and wrench", "工具|维修|工程|tool|repair|maintenance"),
    "✅": ("绿色对号", "Check mark button", "对号|通过|正确|打勾|确认|check|done|yes"),
    "❤️": ("红心", "Red heart", "爱心|喜欢|红色爱心|heart|love"),
    "🎉": ("派对礼花", "Party popper", "庆祝|恭喜|庆典|celebration|party|congrats"),
    "⚙️": ("齿轮", "Gear", "设置|机械|工程|gear|settings"),
    "🐕": ("狗", "Dog", "狗狗|小狗|犬|dog|puppy"),
}


def annotations(data, lang):
    found = {}
    for name in ("annotationsDerived", "annotations"):
        tree = ET.parse(data / f"{name}-{lang}.xml")
        for node in tree.iter("annotation"):
            if node.attrib.get("alt") or not node.text or node.text == "↑↑↑":
                continue
            info = found.setdefault(node.attrib["cp"].replace("\ufe0f", ""), {})
            info[node.attrib.get("type", "keywords")] = node.text.strip()
    return found


def catalog(data):
    zh, en = (annotations(data, lang) for lang in ("zh", "en"))
    result = []
    default_group = group = ""
    for line in (data / "emoji-test.txt").read_text().splitlines():
        if line.startswith("# group: "):
            default_group = group = GROUPS.get(line[9:], "")
        if line.startswith("# subgroup: ") and default_group == "travel":
            section = line.removeprefix("# subgroup: ")
            if section.startswith("transport-"):
                group = "travel"
            elif section == "sky & weather":
                group = "nature"
            elif section == "time":
                group = "objects"
            else:
                group = "places"
        if "; fully-qualified" not in line or not group:
            continue
        points, _, comment = line.partition(";")
        glyph = "".join(chr(int(point, 16)) for point in points.split())
        note = comment.split("#", 1)[1].strip()
        label = re.split(r" E\d+\.\d+ ", note, maxsplit=1)[1]
        primary = glyph.replace("\ufe0f", "")
        zh_item, en_item = zh.get(primary, {}), en.get(primary, {})
        local, english, extra = OVERRIDES.get(glyph, ("", "", ""))
        name = local or zh_item.get("tts") or label
        english = english or en_item.get("tts") or label
        keys = "|".join((zh_item.get("keywords", ""), en_item.get("keywords", ""), extra))
        result.append([glyph, group, name, english, keys, extra])

    group = "signs"
    for line in (ROOT / "tools" / "technical.txt").read_text().splitlines():
        if line == "[tech]":
            group = "tech"
        elif line.strip():
            glyph, name, en_name, keys = line.split("|")
            result.append([glyph, group, name, en_name, keys.replace(" ", "|"), ""])
    seen = set()
    return [item for item in result if item[0] not in seen and not seen.add(item[0])]


def preview_assets(items, font_paths):
    emoji = ImageFont.truetype(font_paths[0], 109)
    fonts = [(ImageFont.truetype(path, 128, index=face),
              TTFont(path, fontNumber=face).getBestCmap())
             for path, face in font_paths[1:]]
    technical = {line.split("|")[0] for line in (ROOT / "tools" / "technical.txt").read_text().splitlines() if "|" in line}
    # Each font glyph is independently loadable by catalog index. Only the
    # current glyphs need to be inflated when the user jumps between groups.
    offsets = []
    with (OUT / "glyphs.dat").open("wb") as target:
        target.write(struct.pack("<4sII", b"KAY2", TILE, len(items)))
        target.seek(4*(len(items)+1), 1)
        for symbol, *_ in items:
            canvas = Image.new("RGBA", (220, 220))
            brush = ImageDraw.Draw(canvas)
            if symbol in technical:
                font = next((font for font, cmap in fonts if ord(symbol) in cmap), None)
                if font is None:
                    raise ValueError(f"No font for {symbol}")
                brush.text((25, 16), symbol, font=font, fill="#DCEDF0")
            else:
                if emoji.getlength(symbol) > 142:
                    raise ValueError(f"Emoji sequence not supported: {symbol}")
                brush.text((8, 4), symbol, font=emoji, embedded_color=True)
            crop = canvas.getbbox()
            if not crop:
                raise ValueError(f"Missing font glyph: {symbol}")
            glyph = canvas.crop(crop)
            if symbol in technical:
                scale = (TILE - 6) / max(glyph.size)
                glyph = glyph.resize(tuple(max(1, round(length*scale)) for length in glyph.size), Image.Resampling.LANCZOS)
            elif max(glyph.size) > TILE - 4:
                raise ValueError(f"Oversize emoji: {symbol}")
            tile = Image.new("RGBA", (TILE, TILE))
            tile.paste(glyph, ((TILE-glyph.width)//2, (TILE-glyph.height)//2))
            offsets.append(target.tell())
            target.write(zlib.compress(tile.convert("RGBa").tobytes("raw", "BGRa"), 6))
        offsets.append(target.tell())
        target.seek(12)
        target.write(struct.pack(f"<{len(offsets)}I", *offsets))


def save_companion_sprite(path):
    sprite = Image.open(path).convert("RGBA")
    # Nearly transparent export artifacts must not determine the sprite's bounds.
    outline = sprite.getchannel("A").point(lambda value: 255 if value >= 8 else 0)
    left, top, right, bottom = outline.getbbox()
    margin = 6
    sprite = sprite.crop((max(0, left - margin), max(0, top - margin),
                          min(sprite.width, right + margin), min(sprite.height, bottom + margin)))
    sprite.thumbnail((550, 550), Image.Resampling.LANCZOS)
    sprite.save(OUT / "kay.png", optimize=True)
    return sprite


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("data", type=Path, nargs="?")
    parser.add_argument("sprite", type=Path, nargs="?")
    parser.add_argument("--glyphs-only", action="store_true")
    parser.add_argument("--catalog-only", action="store_true")
    parser.add_argument("--sprite-only", action="store_true")
    parser.add_argument("--emoji-font", default="/usr/share/fonts/truetype/noto/NotoColorEmoji.ttf")
    args = parser.parse_args()
    OUT.mkdir(exist_ok=True)
    if not args.glyphs_only and (not args.data or not args.sprite):
        parser.error("data and sprite are required unless --glyphs-only is specified")
    if args.sprite_only:
        save_companion_sprite(args.sprite)
        return
    if args.glyphs_only:
        with gzip.open(OUT / "catalog.json.gz") as source:
            items = json.load(source)
    else:
        items = catalog(args.data)
        with gzip.GzipFile(filename="", fileobj=(OUT / "catalog.json.gz").open("wb"),
                           mode="wb", mtime=0) as compressed:
            compressed.write(json.dumps(items, ensure_ascii=False, separators=(",", ":")).encode())
    if args.catalog_only:
        return
    preview_assets(items, [args.emoji_font,
                           ("/usr/share/fonts/truetype/noto/NotoSansMath-Regular.ttf", 0),
                           ("/usr/share/fonts/truetype/noto/NotoSansSymbols2-Regular.ttf", 0),
                           ("/usr/share/fonts/truetype/noto/NotoSansSymbols-Regular.ttf", 0),
                           ("/usr/share/fonts/truetype/noto/NotoSans-Regular.ttf", 0),
                           ("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", 0),
                           ("/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc", 2)])
    if args.glyphs_only:
        return
    sprite = save_companion_sprite(args.sprite)
    icon = Image.new("RGBA", (256, 256))
    avatar = sprite.copy()
    avatar.thumbnail((228, 246), Image.Resampling.LANCZOS)
    icon.alpha_composite(avatar, ((256 - avatar.width) // 2, (256 - avatar.height) // 2))
    icon.save(ROOT / "tools" / "icon.png", optimize=True)
    print("Catalog size", len(items), "localized names",
          sum(row[2] != row[3] for row in items))


if __name__ == "__main__":
    main()
