"""Pack BYVoid/OpenCC ver.1.2.0 data/dictionary into one deterministic asset.
Run with: python tools/pack_variants.py /path/to/OpenCC-ver.1.2.0
No downloads or third-party modules. Single-choice entries follow the first
candidate in source order. Retain identity phrases that protect ambiguous words.
"""
from pathlib import Path
import gzip,sys
root=Path(__file__).resolve().parents[1]
src=Path(sys.argv[1])/"data"/"dictionary"
groups={
 "st":["STPhrases","STCharacters"],"ts":["TSPhrases","TSCharacters"],
 "hk":["HKVariants"],"tw":["TWVariants"],"twTerms":["TWPhrases"],
 "fromHK":["HKVariantsRevPhrases","-HKVariants"],
 "fromTW":["TWPhrasesRev","TWVariantsRevPhrases","-TWVariants"],
 "twGlyphs":["TWVariantsRevPhrases","-TWVariants"],
}
buf=[]
for tag, files in groups.items():
 table={}
 for name in files:
  for line in (src/(name.lstrip("-")+".txt")).read_text(encoding="utf-8").splitlines():
   if not line or line.startswith("#"):continue
   key,choices=line.split("\t")
   if name.startswith("-"):
    for choice in choices.split():table.setdefault(choice,key)
   else:table.setdefault(key,choices.split()[0])
 buf.extend(f"{tag}\t{key}\t{value}\n" for key,value in sorted(table.items()))
print(len(buf),"records")
(root/"assets"/"variants.tsv.gz").write_bytes(gzip.compress("".join(buf).encode(),mtime=0))
