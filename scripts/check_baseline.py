"""Read-only preflight for a full KayDeck v4 private checkout. Python 3.9+."""
import argparse
import json
import re
import struct
import sys
from pathlib import Path
from xml.etree import ElementTree as ET


def check(root, previous):
    problems = []

    def require(condition, message):
        if not condition:
            problems.append(message)

    def read(name):
        return (root / name).read_text(encoding="utf-8-sig")

    for name in (
        "go.mod desktop_core.go main_windows.go desktop_windows.go workspace.go "
        "workspace_windows.go surface.go surface_windows.go theme_windows.go "
        "catalog.go glyph_pixels.go tapedeck.go preferences.go local_store.go "
        "symbol_strip_windows.go convert_windows_test.go desktop_test.go workspace_test.go "
        "winres/winres.json rsrc_windows_amd64.syso assets/ui.otf assets/catalog.json.gz "
        "assets/variants.tsv.gz assets/glyphs.dat assets/Third-Party-Notices.txt "
        "assets/kay.png assets/kay-day.png assets/kay-edge.png assets/kay-interactions.png"
    ).split():
        path = root / name
        require(path.is_file() and path.stat().st_size > 0, "missing or empty: " + name)
    if problems:
        return problems

    require(re.search(r"(?m)^module\s+kaysymbolterminal\s*$", read("go.mod")), "module changed")
    core = read("desktop_core.go")
    m = re.search(r'(?m)^\s*appVersion\s*=\s*"([^"]+)"', core)
    if not m:
        return ["appVersion missing"]
    version = m[1]
    if not re.fullmatch(r"4\.(?:0|[1-9]\d*)\.(?:0|[1-9]\d*)(?:-(?:alpha|beta|rc)\.[1-9]\d*)?", version):
        return ["invalid v4 appVersion: " + version]
    product = version.split("-")[0]
    config = json.loads(read("winres/winres.json"))
    fixed_info = config["RT_VERSION"]["#1"]["0000"]
    fixed = fixed_info["fixed"]
    strings = fixed_info["info"]["0409"]
    manifest = config["RT_MANIFEST"]["#1"]["0409"]["identity"]
    numeric = fixed["file_version"]
    if not re.fullmatch(re.escape(product) + r"\.[1-9]\d*", numeric):
        return ["file_version must match appVersion core and a positive build number"]
    numbers = list(map(int, numeric.split(".")))
    if max(numbers) > 65535:
        return ["Windows version component exceeds 65535"]
    if previous is not None:
        require(numbers[-1] > previous, "build number must increase within the same core version")
    require(fixed["product_version"] == strings["FileVersion"] == manifest["version"] == numeric,
            "winres numeric versions disagree")
    require(strings["ProductVersion"] == product, "ProductVersion must equal " + product)
    icons = config["RT_GROUP_ICON"]["APP"]["0000"]
    require(bool(icons), "empty icon list")
    for name in icons:
        icon = root / "winres" / name
        require(icon.is_file() and icon.read_bytes().startswith(b"\x89PNG\r\n\x1a\n"),
                "missing or invalid icon: " + name)

    data = (root / "rsrc_windows_amd64.syso").read_bytes()
    require(data[:2] == b"\x64\x86", "resource object is not amd64 COFF")
    # Check markers from this project's resource producer, not an arbitrary PE parser.
    major, minor, patch, build = numbers
    pair = struct.pack("<4H", minor, major, build, patch)
    tag = struct.pack("<II", 0xFEEF04BD, 0x10000)
    require(tag + pair + pair in data, "stale or missing fixed versions in .syso")
    for key, value in (("FileVersion", numeric), ("ProductVersion", product)):
        marker = (key + "\0").encode("utf-16le")
        start = data.find(marker)
        tail = data[start + len(marker):start + len(marker) + 4 + 2 * len(value)]
        value_bytes = (value + "\0").encode("utf-16le")
        require(start >= 0 and tail.startswith((value_bytes, b"\0\0" + value_bytes)),
                "unexpected .syso " + key)
    xml = re.search(rb"<assembly\b.*?</assembly>", data, re.S)
    node = ET.fromstring(xml[0]).find("{*}assemblyIdentity") if xml else None
    require(node is not None and node.get("version") == numeric and node.get("name") == manifest["name"],
            "stale or missing manifest in .syso")
    print("appVersion", version, "| Windows", numeric, "| module files", len(list(root.glob("*.go"))))
    return problems


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parent.parent)
    parser.add_argument("--previous-build", type=int, help="previous build for the SAME core version")
    args = parser.parse_args()
    try:
        errors = check(args.root, args.previous_build)
    except (OSError, ValueError, KeyError, TypeError, ET.ParseError) as exc:
        errors = ["cannot parse baseline: " + str(exc)]
    for error in errors:
        print("FAIL:", error, file=sys.stderr)
    if errors:
        return 1
    print("PASS: selected files and version markers only. Run Go tests and Windows checks separately.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
