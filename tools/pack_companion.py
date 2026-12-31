"""Build the aligned desktop-companion poses and edge art."""

import argparse
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
CELL_WIDTH, CELL_HEIGHT = 336, 400
FLOOR_X, FLOOR_Y = 164, 391


def split(path, rows):
    sheet = Image.open(path).convert("RGBA")
    for row in range(rows):
        for col in range(3):
            yield sheet.crop((col * sheet.width // 3, row * sheet.height // rows,
                              (col + 1) * sheet.width // 3, (row + 1) * sheet.height // rows))


def to_cell(sprite, scale, center=None):
    alpha = sprite.getchannel("A")
    sprite.putalpha(alpha.point(lambda value: 0 if value < 14 else 255 if value >= 246 else value))
    outline = alpha.point(lambda value: 255 if value >= 40 else 0)
    left, top, right, bottom = outline.getbbox()
    if center is None:
        shoes = outline.crop((0, bottom - 22, sprite.width, bottom)).getbbox()
        center = (shoes[0] + shoes[2]) / 2
    # Two pixels of additional alpha preserve the outer ink line after resizing.
    rect = (max(0, left - 2), max(0, top - 2),
            min(sprite.width, right + 2), min(sprite.height, bottom + 2))
    sprite = sprite.crop(rect)
    sprite = sprite.resize((round(sprite.width * scale), round(sprite.height * scale)), Image.Resampling.LANCZOS)
    x = FLOOR_X - round((center - rect[0]) * scale)
    y = FLOOR_Y - round((bottom - rect[1]) * scale)
    if min(x, y) < 0 or x + sprite.width > CELL_WIDTH or y + sprite.height > CELL_HEIGHT:
        raise ValueError(("frame exceeds atlas boundary", x, y, sprite.size))
    cell = Image.new("RGBA", (CELL_WIDTH, CELL_HEIGHT))
    cell.alpha_composite(sprite, (x, y))
    return cell


def pack(base, snack, bites):
    original = Image.open(base).convert("RGBA")
    standing_height = 4 * CELL_HEIGHT
    if original.width != 3 * CELL_WIDTH or original.height < standing_height:
        raise ValueError("base atlas must provide the first twelve interaction poses")
    frames = [to_cell(cell, .943, 222) for cell in split(snack, 3)]
    # The contact poses are redrawn at mouth height, preserving the two
    # gloves and jacket silhouette as the cookie gets smaller.
    strike_frames = list(split(bites, 3))[3:6]
    frames.extend(to_cell(cell, .943, 222) for cell in strike_frames)
    atlas = Image.new("RGBA", (3 * CELL_WIDTH, standing_height + 4 * CELL_HEIGHT))
    atlas.alpha_composite(original.crop((0, 0, original.width, standing_height)))
    for i, frame in enumerate(frames):
        atlas.alpha_composite(frame, (i % 3 * CELL_WIDTH, standing_height + i // 3 * CELL_HEIGHT))
    return atlas


def pack_edge(path):
    original = Image.open(path).convert("RGBA")
    original.putalpha(original.getchannel("A").point(lambda a: 0 if a < 18 else 255 if a >= 246 else a))
    # Keep the full head. The renderer takes the ear from this same drawing.
    return original.resize((336, 336), Image.Resampling.LANCZOS)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("base", type=Path)
    parser.add_argument("snack", type=Path)
    parser.add_argument("bites", type=Path)
    parser.add_argument("edge", type=Path)
    args = parser.parse_args()
    pack(args.base, args.snack, args.bites).save(ROOT / "assets" / "kay-interactions.png", optimize=True)
    pack_edge(args.edge).save(ROOT / "assets" / "kay-edge.png", optimize=True)
