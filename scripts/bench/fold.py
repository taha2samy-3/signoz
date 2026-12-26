#!/usr/bin/env python3
"""Convert the output of `go tool pprof -raw` to folded stacks for flamegraph.pl.

Usage: go tool pprof -raw PROFILE | fold.py SAMPLE_TYPE > stacks.folded

SAMPLE_TYPE is a sample type of the profile, such as cpu or alloc_space. The
stackcollapse-go.pl script of the FlameGraph project only reads CPU profiles.
"""

import collections
import re
import sys

LOCATION = re.compile(r"^\s*(\d+): 0x[0-9a-f]+(?: M=\d+)?\s*(.*)$")
SOURCE = re.compile(r"\s+\S*:\d+(?::\d+)?(?: s=\d+)?(?:\([^)]*\))?$")


def fold(lines, wanted):
    section, column = None, None
    samples, locations, current = [], collections.defaultdict(list), None
    for raw in lines:
        line = raw.rstrip("\n")
        if line.startswith("Samples:"):
            section = "types"
            continue
        if line.startswith("Locations"):
            section = "locations"
            continue
        if line.startswith("Mappings"):
            break
        if section == "types":
            types = [t.split("/")[0] for t in line.replace("[dflt]", "").split()]
            if wanted not in types:
                raise SystemExit(f"sample type {wanted!r} not in {types}")
            column, section = types.index(wanted), "samples"
        elif section == "samples":
            values, sep, stack = line.partition(":")
            numbers = values.split()
            # Other lines hold labels, for example "bytes:[1024]".
            if sep and numbers and all(n.lstrip("-").isdigit() for n in numbers):
                samples.append((int(numbers[column]), stack.split()))
        elif section == "locations":
            match = LOCATION.match(line)
            if match:
                current, frame = match.group(1), match.group(2)
            else:
                frame = line.strip()
            name = SOURCE.sub("", frame).strip().replace(";", ":")
            if name:
                # Inlined calls are listed innermost first.
                locations[current].append(name)
    stacks = collections.Counter()
    for value, stack in samples:
        frames = [name for location in stack for name in (locations.get(location) or ["unknown"])]
        if value > 0 and frames:
            stacks[";".join(reversed(frames))] += value
    return stacks


if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit(__doc__)
    result = fold(sys.stdin, sys.argv[1])
    if not result:
        raise SystemExit("no samples in profile")
    for stack, value in sorted(result.items()):
        print(stack, value)
