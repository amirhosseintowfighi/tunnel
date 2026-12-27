#!/usr/bin/env python3
"""Copy the licence files of every crate in a Rust program to a directory.

usage: cargo metadata ... | crate-licenses.py OUTDIR
Prints the crates that come without a licence file; their licence is then only
named in OUTDIR/index.txt.
"""
import json, os, re, shutil, sys

out = sys.argv[1]
meta = json.load(sys.stdin)
used = {n["id"] for n in meta["resolve"]["nodes"]}
os.makedirs(out, exist_ok=True)
rows, bare = [], []
for p in sorted(meta["packages"], key=lambda p: (p["name"], p["version"])):
    if p["id"] not in used or p["source"] is None:  # None: the program's own crates
        continue
    name = f'{p["name"]}-{p["version"]}'
    src = os.path.dirname(p["manifest_path"])
    files = [f for f in sorted(os.listdir(src))
             if re.match(r"(?i)(licen[sc]e|copying|copyright|notice|unlicense)", f) and os.path.isfile(os.path.join(src, f))]
    for f in files:
        os.makedirs(os.path.join(out, name), exist_ok=True)
        shutil.copyfile(os.path.join(src, f), os.path.join(out, name, f))
    if not files:
        bare.append(name)
    rows.append(f'{name:44} {p["license"] or "see its files"}  {p["repository"] or ""}')
with open(os.path.join(out, "index.txt"), "w") as f:
    f.write("\n".join(rows) + "\n")
print(f"    {len(rows)} crates; without a licence file of their own: {', '.join(bare) or 'none'}")
