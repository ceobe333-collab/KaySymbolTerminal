"""Build the application font from Noto Sans CJK SC Regular (TTC index 2)."""
import argparse
import gzip
import json
from pathlib import Path

from fontTools import subset
from fontTools.ttLib import TTFont

ROOT = Path(__file__).resolve().parents[1]


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("font", type=Path)
    args = parser.parse_args()
    font = TTFont(args.font, fontNumber=2)
    characters = set(chr(value) for value in range(0x20, 0x100))
    # Search terms and destination window titles also need common Chinese glyphs.
    for lead in range(0xA1, 0xF8):
        row = b"".join(bytes((lead, trail)) for trail in range(0xA1, 0xFF))
        characters.update(row.decode("gb2312", errors="ignore"))
    # Cover both sides of the offline conversion tables on machines without
    # a CJK system font. The neutral source family is renamed below.
    with gzip.open(ROOT / "assets" / "variants.tsv.gz", "rt", encoding="utf-8") as file:
        characters.update(file.read())
    for source in ROOT.glob("*.go"):
        characters.update(source.read_text(encoding="utf-8"))
    with gzip.open(ROOT / "assets" / "catalog.json.gz", "rt", encoding="utf-8") as file:
        for _, _, name, _, _, _ in json.load(file):
            characters.update(name)
    options = subset.Options()
    options.name_IDs = ["*"]
    options.name_legacy = True
    options.name_languages = ["*"]
    sub = subset.Subsetter(options)
    sub.populate(unicodes={ord(character) for character in characters})
    sub.subset(font)
    names = font["name"]
    names.names = [record for record in names.names if record.nameID not in (1, 2, 3, 4, 6, 16, 17)]
    for name_id, name in {
        1: "Kay Terminal Sans",
        2: "Regular",
        3: "Kay Terminal Sans Regular v1",
        4: "Kay Terminal Sans Regular",
        6: "KayTerminalSans-Regular",
        16: "Kay Terminal Sans",
        17: "Regular",
    }.items():
        names.setName(name, name_id, 3, 1, 0x409)
        names.setName(name, name_id, 1, 0, 0)
    cff = font["CFF "].cff
    cff.fontNames[0] = "KayTerminalSans-Regular"
    cff.topDictIndex[0].FamilyName = "Kay Terminal Sans"
    cff.topDictIndex[0].FullName = "Kay Terminal Sans Regular"
    font.save(ROOT / "assets" / "ui.otf")


if __name__ == "__main__":
    main()
