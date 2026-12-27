#!/usr/bin/env python3
"""Turn pytest JUnit XML files into a single Markdown PR comment.

Usage: integration_report.py RESULTS_DIR [--run URL] [--output FILE] [--check]

RESULTS_DIR is searched recursively for junit-*.xml files produced by pytest.
With --check, exits with status 1 if any suite failed, errored, or is missing.
"""

import argparse
import glob
import os
import re
import sys
import xml.etree.ElementTree as ET

MARKER = "<!-- community-integration -->"
LIMIT = 64000  # GitHub rejects comments over 65536 characters.


def clean_cell(text):
    return re.sub(r"\s+", " ", str(text)).replace("|", "\\|").replace("`", "'")


def parse_junit(path):
    name = os.path.basename(path)
    if name.startswith("junit-") and name.endswith(".xml"):
        name = name[len("junit-") : -len(".xml")]
    tree = ET.parse(path)
    root = tree.getroot()
    suites = [root] if root.tag == "testsuite" else list(root.findall("testsuite"))

    tests = failures = errors = skipped = 0
    duration = 0.0
    failed_cases = []
    for suite in suites:
        tests += int(suite.attrib.get("tests", 0))
        failures += int(suite.attrib.get("failures", 0))
        errors += int(suite.attrib.get("errors", 0))
        skipped += int(suite.attrib.get("skipped", 0))
        duration += float(suite.attrib.get("time", 0.0))
        for case in suite.findall("testcase"):
            bad = case.find("failure")
            if bad is None:
                bad = case.find("error")
            if bad is not None:
                node = f"{case.attrib.get('classname', '')}::{case.attrib.get('name', '')}".strip(":")
                msg = bad.attrib.get("message") or (bad.text or "").strip().splitlines()[0] if (bad.attrib.get("message") or (bad.text or "").strip()) else bad.tag
                failed_cases.append((node, msg[:240]))

    passed = max(tests - failures - errors - skipped, 0)
    return {
        "suite": name,
        "tests": tests,
        "passed": passed,
        "failures": failures,
        "errors": errors,
        "skipped": skipped,
        "duration": duration,
        "failed_cases": failed_cases,
    }


def render_report(results, run_url=None):
    lines = [
        MARKER,
        "## Integration test report",
        "",
    ]
    if run_url:
        lines += [f"[Full CI run and logs]({run_url}).", ""]

    if not results:
        lines += ["❌ No JUnit XML reports were produced.", ""]
        return "\n".join(lines), 1

    totals = {k: sum(r[k] for r in results) for k in ("tests", "passed", "failures", "errors", "skipped", "duration")}
    has_failures = (totals["failures"] + totals["errors"]) > 0
    status_line = "❌ Some integration suites failed." if has_failures else "✅ All reported integration suites passed."
    lines += [status_line, ""]

    lines += [
        "| Suite | Status | Passed | Failed | Errors | Skipped | Time |",
        "| --- | --- | ---: | ---: | ---: | ---: | ---: |",
    ]
    for r in sorted(results, key=lambda item: (item["failures"] + item["errors"] == 0, item["suite"])):
        badge = "❌" if (r["failures"] + r["errors"]) > 0 else "✅"
        lines.append(
            f"| `{clean_cell(r['suite'])}` | {badge} | {r['passed']} | {r['failures']} | {r['errors']} | {r['skipped']} | {r['duration']:.1f}s |"
        )
    lines.append(
        f"| **Total** | {'❌' if has_failures else '✅'} | **{totals['passed']}** | **{totals['failures']}** | **{totals['errors']}** | **{totals['skipped']}** | **{totals['duration']:.1f}s** |"
    )
    lines.append("")

    failure_blocks = []
    for r in sorted(results, key=lambda item: item["suite"]):
        if not r["failed_cases"]:
            continue
        body_lines = [f"- `{clean_cell(node)}`: {clean_cell(msg)}" for node, msg in r["failed_cases"][:25]]
        if len(r["failed_cases"]) > 25:
            body_lines.append(f"- and {len(r['failed_cases']) - 25} more")
        failure_blocks.append(f"<details><summary>{clean_cell(r['suite'])} ({len(r['failed_cases'])} failed)</summary>\n\n" + "\n".join(body_lines) + "\n\n</details>")

    text = "\n".join(lines)
    if failure_blocks:
        section = "### Failures\n\n" + "\n\n".join(failure_blocks) + "\n"
        if len(text) + len(section) <= LIMIT:
            text += "\n" + section
        else:
            text += "\n### Failures\n\nToo long for a comment. See the CI run logs.\n"
    return text, 1 if has_failures else 0


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("results_dir")
    parser.add_argument("--run")
    parser.add_argument("--output")
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()

    paths = sorted(glob.glob(os.path.join(args.results_dir, "**", "junit-*.xml"), recursive=True))
    results = []
    for path in paths:
        try:
            results.append(parse_junit(path))
        except ET.ParseError as exc:
            results.append({
                "suite": os.path.basename(path),
                "tests": 0,
                "passed": 0,
                "failures": 0,
                "errors": 1,
                "skipped": 0,
                "duration": 0.0,
                "failed_cases": [("parse_error", str(exc))],
            })

    text, exit_code = render_report(results, args.run)
    if args.output:
        with open(args.output, "w", encoding="utf-8") as file:
            file.write(text)
    else:
        print(text)
    return exit_code if args.check else 0


if __name__ == "__main__":
    sys.exit(main())
