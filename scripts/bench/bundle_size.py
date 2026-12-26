#!/usr/bin/env python3
"""Print the gzip size of a frontend build as JSON. Usage: bundle_size.py BUILD_DIR"""

import gzip
import json
import pathlib
import re
import sys


def measure(build):
    """Return total sizes per file type, and the size of every JavaScript chunk."""
    totals, chunks = {"js": 0, "css": 0}, {}
    for path in sorted(pathlib.Path(build).rglob("*")):
        kind = path.suffix.lstrip(".")
        if kind not in totals or not path.is_file():
            continue
        size = len(gzip.compress(path.read_bytes(), 6))
        totals[kind] += size
        if kind == "js":
            # Drop the content hash, so that chunks of two builds can be matched.
            name = re.sub(r"[-.][A-Za-z0-9_-]{8}\.js$", ".js", path.name)
            chunks[name] = chunks.get(name, 0) + size
    index = pathlib.Path(build, "index.html")
    initial = 0
    if index.exists():
        for asset in set(re.findall(r'(?:src|href)="[^"]*?([^"/]+\.(?:js|css))"', index.read_text(encoding="utf-8"))):
            for path in pathlib.Path(build).rglob(asset):
                initial += len(gzip.compress(path.read_bytes(), 6))
                break
    return {"totals": totals, "initial": initial, "chunks": chunks}


if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit(__doc__)
    json.dump(measure(sys.argv[1]), sys.stdout, indent=2)
