"""Makes the site's two web fonts from FOT-Rodin NTLG Pro. The typeface is licensed: keep the results out of the repository.

    python3 build_fonts.py <folder with the .otf files> <wiimusic-data/fonts>

Needs fonttools and brotli. Rodin is a Japanese typeface, so its plain "…" and curly quotes fill a whole square and the
dots float at mid height. Its "pwid" alternates are the Western ones; they are made the default here.
"""

import sys
from pathlib import Path

from fontTools import subset
from fontTools.ttLib import TTFont

TEXT = [*range(0x20, 0x7F), *range(0xA0, 0x180), 0x2013, 0x2014, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2026, 0x2122]


def western(font):
    """Maps each character to its proportional alternate."""
    gsub, swap = font["GSUB"].table, {}
    for record in gsub.FeatureList.FeatureRecord:
        if record.FeatureTag == "pwid":
            for index in record.Feature.LookupListIndex:
                for table in gsub.LookupList.Lookup[index].SubTable:
                    swap |= getattr(getattr(table, "ExtSubTable", table), "mapping", {})
    for table in font["cmap"].tables:
        if table.isUnicode() and hasattr(table, "cmap"):
            for code in (0x2018, 0x2019, 0x201C, 0x201D, 0x2026):
                if code in table.cmap:
                    table.cmap[code] = swap.get(table.cmap[code], table.cmap[code])


def main():
    source, out = Path(sys.argv[1]), Path(sys.argv[2])
    out.mkdir(parents=True, exist_ok=True)
    for weight in ("B", "EB"):
        font = TTFont(source / f"FOT-RodinNTLGPro-{weight}.otf")
        western(font)
        options = subset.Options(flavor="woff2", layout_features=["kern", "liga"], hinting=False, desubroutinize=True)
        cut = subset.Subsetter(options)
        cut.populate(unicodes=TEXT)
        cut.subset(font)
        subset.save_font(font, str(out / f"rodin-{weight}.woff2"), options)


if __name__ == "__main__":
    main()
