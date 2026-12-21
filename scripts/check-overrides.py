"""Check upstream inputs before copying whole-file overrides into an Orbital build."""

import argparse
import hashlib
import subprocess
from pathlib import Path

root = Path(__file__).resolve().parents[1]
overrides = root / "orbital/overrides"
upstream = root / "sub2api"
manifest = root / "orbital/upstream.sha256"
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--ref", help="compare with an upstream Git revision instead of sub2api/")
parser.add_argument("--record", action="store_true", help="record local upstream hashes after manual review")
args = parser.parse_args()
if args.record and args.ref:
    parser.error("record only from the checked-out source")

paths = sorted(p.relative_to(overrides).as_posix() for p in overrides.rglob("*") if p.is_file() and p.name != ".DS_Store")
if args.ref:
    ref = subprocess.check_output(["git", "rev-parse", "--verify", "--end-of-options", args.ref + "^{commit}"], cwd=root, text=True).strip()
    tree = set(subprocess.check_output(["git", "ls-tree", "-r", "--name-only", ref], cwd=root, text=True).splitlines())


def exists(path):
    return path in tree if args.ref else (upstream / path).is_file()


def digest(path):
    if args.ref:
        data = subprocess.check_output(["git", "show", ref + ":" + path], cwd=root)
    else:
        data = (upstream / path).read_bytes()
    return hashlib.sha256(data).hexdigest()


issues = []
hashes = {}
for path in paths:
    if not exists(path):
        issues.append("上游已移除或改名 " + path)
    else:
        hashes[path] = digest(path)
for name, target in [("frontend", "frontend/src/orbital/"), ("backend", "backend/")]:
    folder = root / "orbital" / name
    for p in folder.rglob("*"):
        if p.is_file() and exists(target + p.relative_to(folder).as_posix()):
            issues.append("自有模块与上游路径冲突 " + str(p.relative_to(root)))

if args.record and not issues:
    manifest.write_text("".join(f"{d}  {p}\n" for p, d in hashes.items()))
else:
    recorded = {p: d for d, p in (line.split("  ", 1) for line in manifest.read_text().splitlines())}
    for path in sorted(set(hashes) | set(recorded)):
        if hashes.get(path) != recorded.get(path):
            issues.append("需复核覆盖文件 " + path)
if issues:
    raise SystemExit("\n".join(issues))
print(f"已核对 {len(hashes)} 个覆盖文件和自有模块的目标路径。")
