#!/usr/bin/env python3
"""Fail when a Lean model cites a Go file or symbol that no longer exists."""

import pathlib
import re
import sys

LEAN = pathlib.Path(__file__).resolve().parents[1]
ROOT = LEAN.parent
CITE = re.compile(r"`?((?:internal|cmd)/[\w./-]+\.go)`?((?:[ ,]+`[A-Za-z_]\w*`)+)")
SYM = re.compile(r"`([A-Za-z_]\w*)`")

bad = 0
for lean in sorted((LEAN / "CaptchaSolver").glob("*.lean")):
    for m in CITE.finditer(lean.read_text()):
        path, syms = m.group(1), SYM.findall(m.group(2))
        src = ROOT / path
        if not src.exists():
            print(f"{lean.name}: missing file {path}")
            bad += 1
            continue
        text = src.read_text()
        for sym in syms:
            decl = rf"^(?:func|const|var|type)\s+(?:\([^)]*\)\s*)?{sym}\b"
            if not re.search(decl, text, re.M):
                print(f"{lean.name}: {path} has no declaration {sym}")
                bad += 1
print(f"citation problems: {bad}")
sys.exit(1 if bad else 0)
