"""Judge a probe report: check_report.py REPORT MIN_MBIT "names that must work" ["names that must not"]

Works = up and at least MIN_MBIT in both directions. Of a carrier that must not
work (the filter of the test cuts it) less than 1 Mbit/s may arrive. Every
carrier in the report must be in one of the lists: nothing goes unjudged.
"""
import json, sys

path, least, good = sys.argv[1], float(sys.argv[2]), sys.argv[3].split()
cut = sys.argv[4].split() if len(sys.argv) > 4 else []
res = {c["name"]: c for c in json.load(open(path))["results"]}
bad = []
for n in good + cut:
    c = res.pop(n, None)
    if c is None:
        bad.append(f"{n}: not in the report")
        continue
    down, up = c.get("down_mbps") or 0, c.get("up_mbps") or 0
    s = f"{'up' if c.get('up') else 'down'}, {down:.1f} down / {up:.1f} up Mbit/s"
    if n in good and not (c.get("up") and min(down, up) >= least):
        bad.append(f"{n} should work: {s} {c.get('note', '')}")
    if n in cut and c.get("up") and max(down, up) >= 1:
        bad.append(f"{n} should be cut by the filter: {s}")
    v = c.get("verdict")
    if n in good and v not in ("good", "weak") or n in cut and v not in ("cut", "down"):
        bad.append(f"{n} is called {v}: {s}")
bad += [f"{n}: in neither list" for n in res]
print("\n".join("  WRONG " + b for b in bad) if bad else "PASS")
sys.exit(bool(bad))
