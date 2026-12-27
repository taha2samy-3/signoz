#!/usr/bin/env python3
"""Turn benchmark results into a Markdown report.

Usage: report.py RESULTS_DIR --baseline SHA --current SHA [--images URL] [--run URL]
                 [--output FILE] [--check]

RESULTS_DIR may contain micro/, system/ and frontend/, as written by the
benchmark scripts. With --check, exits with status 1 when the current version
fails requests or returns other data than the baseline. Slower results are
reported, but never fail the check: shared CI machines are too noisy for that.
"""

import argparse
import glob
import json
import os
import re
import statistics
import sys

MARKER = "<!-- community-bench -->"
LIMIT = 64000  # GitHub rejects comments over 65536 characters.
SLOWER, FASTER, SAME = "🔴 slower", "🟢 faster", ""


def compare(baseline, current, min_change=0.10, min_delta=0.0):
    """Judge one measurement per round and version (lower is better).

    A change only counts when all rounds of one version are on the same side of
    all rounds of the other one, and the medians differ enough.
    """
    if len(baseline) < 2 or len(current) < 2:
        return SAME
    old, new = statistics.median(baseline), statistics.median(current)
    if abs(new - old) < min_delta or (old > 0 and abs(new - old) / old < min_change):
        return SAME
    if min(current) > max(baseline):
        return SLOWER
    if max(current) < min(baseline):
        return FASTER
    return SAME


def change(old, new):
    return "n/a" if not old else f"{(new - old) / old * 100:+.0f}%"


def ms(value):
    return f"{value:.1f}" if value < 100 else f"{value:.0f}"


def size(value):
    for unit in ("B", "KB", "MB", "GB"):
        if abs(value) < 1024 or unit == "GB":
            return f"{value:.0f} {unit}" if unit == "B" else f"{value:.1f} {unit}"
        value /= 1024
    return ""


def cell(text):
    return re.sub(r"\s+", " ", str(text)).replace("|", "\\|").replace("`", "'")


def details(title, body, is_open=False):
    return f"<details{' open' if is_open else ''}><summary>{title}</summary>\n\n{body}\n\n</details>\n"


def table(header, rows, align=None):
    align = align or ["---"] + ["---:"] * (len(header) - 1)
    return "\n".join("| " + " | ".join(row) + " |" for row in [header, align, *rows])


def typical(values):
    """Geometric mean: every kind of request counts the same, fast or slow."""
    return statistics.geometric_mean(values) if values and all(v > 0 for v in values) else 0


def load_rounds(folder, version, suffix="json"):
    files = sorted(glob.glob(os.path.join(folder, f"{version}.[0-9]*.{suffix}")))
    pattern = re.compile(rf"{version}\.\d+\.{re.escape(suffix)}$")
    result = []
    for name in files:
        if pattern.search(name):
            with open(name, encoding="utf-8") as file:
                result.append(json.load(file))
    return result


def read(folder, name):
    path = os.path.join(folder, name)
    if not os.path.exists(path):
        return None
    with open(path, encoding="utf-8") as file:
        return file.read()


class Report:
    def __init__(self, images=None):
        self.images = images
        self.problems = []  # fail the check
        self.warnings = []
        self.changes = []
        self.summary = []
        self.sections = []

    def image(self, name, title):
        if not self.images:
            return ""
        return f"**{title}**\n\n[![{title}]({self.images}/{name}.png)]({self.images}/{name}.png)\n"

    def system(self, folder):
        baseline, current = load_rounds(folder, "baseline"), load_rounds(folder, "current")
        if not baseline or not current:
            self.problems.append("The load test did not finish. See the log of the `system` job.")
            return
        rows = []
        times, memories, failures = ([], []), ([], []), [0, 0]
        for name in current[0]:
            new = [r[name] for r in current]
            old = [r[name] for r in baseline if name in r]
            failed = sum(sum((r.get("errors") or {}).values()) for r in new)
            failed_before = sum(sum((r.get("errors") or {}).values()) for r in old)
            messages = {message for r in new for message in (r.get("errors") or {})}
            if failed:
                text = f"`{name}`: {failed} of {sum(r['requests'] for r in new)} requests failed: {cell(sorted(messages)[0])}"
                if failed_before:
                    self.warnings.append(f"{text} (the baseline fails too)")
                else:
                    self.problems.append(text)
            if not failed and all(r["empty"] for r in new) and name not in EMPTY_IS_FINE:
                self.warnings.append(f"`{name}` returned no data, so its time says little")

            old_hashes, new_hashes = {r["hash"] for r in old if r["hash"]}, {r["hash"] for r in new if r["hash"]}
            if len(old_hashes) == 1 and len(new_hashes) == 1 and old_hashes != new_hashes:
                self.problems.append(f"`{name}` returns **different data** than the baseline")
            elif len(old_hashes) > 1 or len(new_hashes) > 1:
                self.warnings.append(f"`{name}` returned different data for the same request, in the same version")

            p50 = [[r["p50Ms"] for r in side] for side in (old, new)]
            p95 = [[r["p95Ms"] for r in side] for side in (old, new)]
            verdict = compare(*p50, min_delta=2)
            med = [statistics.median(values) if values else 0 for values in (*p50, *p95)]
            if verdict:
                self.changes.append(f"{verdict}: `{name}` {ms(med[0])} → {ms(med[1])} ms ({change(med[0], med[1])})")
            memory = [[r["allocBytes"] for r in side if "allocBytes" in r] for side in (old, new)]
            memory_med = [statistics.median(values) if values else 0 for values in memory]
            memory_verdict = compare(*memory, min_change=0.15, min_delta=20 * 1024)
            if memory_verdict:
                word = "🟢 less memory" if memory_verdict == FASTER else "🔴 more memory"
                self.changes.append(f"{word}: `{name}` {size(memory_med[0])} → {size(memory_med[1])} per request ({change(*memory_med)})")
            if old:
                for side in (0, 1):
                    times[side].append(med[side])
                    memories[side].append(memory_med[side])
                    failures[side] += (failed_before, failed)[side]
            rows.append((med[3], [
                name, ms(med[0]), ms(med[1]), change(med[0], med[1]), ms(med[2]), ms(med[3]),
                *(size(m) if m else "" for m in memory_med), str(failed), verdict,
            ]))
        rows.sort(key=lambda row: -row[0])
        for label, sides, show in (("Response time, typical request", times, lambda v: f"{ms(v)} ms"), ("Server memory per request, typical", memories, size)):
            old, new = (typical(side) for side in sides)
            if old and new:
                self.summary.append([label, show(old), show(new), change(old, new)])
        self.summary.append(["Failed requests", str(failures[0]), str(failures[1]), ""])

        processes = [load_rounds(folder, version, "process.json") for version in ("baseline", "current")]
        process_rows = []
        for label, key, show in (("Startup", "startupMs", lambda v: f"{v:.0f} ms"), ("Peak memory", "peakMemoryBytes", size)):
            old, new = ([p[key] for p in side] for side in processes)
            if old and new:
                a, b = statistics.median(old), statistics.median(new)
                verdict = compare(old, new)
                process_rows.append([label, show(a), show(b), change(a, b), verdict])
                if verdict:
                    self.changes.append(f"{verdict}: {label.lower()} {show(a)} → {show(b)} ({change(a, b)})")
        growth = [[p["goroutinesAfter"] - p["goroutinesBefore"] for p in side] for side in processes]
        if all(growth):
            a, b = (statistics.median(side) for side in growth)
            process_rows.append(["Goroutines left after load", f"{a:+.0f}", f"{b:+.0f}", "", ""])
            if b > 50 and b > 2 * max(a, 1):
                self.warnings.append(f"possible goroutine leak: {b:.0f} more goroutines after the load than before it")

        manifest = json.loads(read(folder, "manifest.json") or "{}")
        for signal, data in manifest.get("ingestion", {}).items():
            process_rows.append([f"Stored {signal}", "", f"{data['stored']:,} ({data['perSecond']:,.0f}/s)", "", ""])
            if data["stored"] < data["sent"] or data["errors"]:
                self.warnings.append(f"{signal}: only {data['stored']:,} of {data['sent']:,} records were stored")

        body = "Real ClickHouse and server, 4 parallel requests, median of all rounds, slowest first. Times in ms, memory is what the server allocates per request.\n\n"
        body += table(["Request", "p50 before", "p50 now", "Change", "p95 before", "p95 now", "Memory before", "Memory now", "Failed", ""], [row for _, row in rows]) + "\n\n"
        body += table(["Server", "Before", "Now", "Change", ""], process_rows) + "\n"
        logs = [read(folder, f"{version}.server.log") for version in ("baseline", "current")]
        messages_before, messages = (server_errors(log or "") for log in logs)
        if logs[0] is not None:
            self.warnings += [f"new error in the server log: {cell(m)[:200]}" for m in sorted(messages.keys() - messages_before.keys())]
            self.changes += [f"🟢 no longer in the server log: {cell(m)[:200]}" for m in sorted(messages_before.keys() - messages.keys())]
        if messages:
            body += "\n" + details(f"Errors in the server log ({sum(messages.values())})", table(
                ["Message", "Count"], [[cell(m)[:200], str(n)] for m, n in sorted(messages.items(), key=lambda i: -i[1])[:15]]))
        self.sections.append(("Server under load", body))

        body = self.image("server-cpu", "Server CPU time") + "\n" + self.image("server-diff", "Change from the baseline: red is more, blue is less")
        body += "\n" + self.image("server-mem", "Server allocations")
        for name, title in (("current.cpu.top.txt", "Functions that use the most CPU"), ("current.mem.top.txt", "Functions that allocate the most memory")):
            text = read(folder, name)
            if text:
                body += "\n" + details(title, f"```\n{text.strip()}\n```")
        self.sections.append(("Where the server spends its time", body))

        queries = json.loads(read(folder, "clickhouse.queries.json") or '{"data": []}')["data"]
        if queries:
            total = sum(float(q["totalMs"]) for q in queries) or 1
            rows = [[
                f"`{cell(q['query'])[:160]}`", str(q["calls"]), str(q["avgMs"]), str(q["p95Ms"]), f"{float(q['totalMs']) / total * 100:.0f}%",
                f"{float(q['avgReadRows']):,.0f}", size(float(q["peakMemoryBytes"])),
            ] for q in queries]
            body = table(["Query", "Calls", "Avg ms", "p95 ms", "Share", "Rows read", "Peak memory"], rows)
            for q in queries:
                if int(q["failed"]):
                    self.warnings.append(f"ClickHouse: {q['failed']} failed queries: {cell(q['exception'])[:200]}")
            body = self.image("clickhouse-cpu", "ClickHouse CPU time") + "\n" + details("Most expensive ClickHouse queries", body)
            self.sections.append(("ClickHouse", body))

    def frontend(self, folder):
        sizes = [json.loads(read(folder, f"{version}.size.json") or "null") for version in ("baseline", "current")]
        if not all(sizes):
            self.problems.append("The frontend benchmark did not finish. See the log of the `frontend` job.")
            return
        old, new = sizes
        rows = [[label, size(a), size(b), change(a, b)] for label, a, b in (
            ("Loaded on every page", old["initial"], new["initial"]),
            ("All JavaScript", old["totals"]["js"], new["totals"]["js"]),
            ("All CSS", old["totals"]["css"], new["totals"]["css"]),
        )]
        if new["totals"]["js"] > old["totals"]["js"] * 1.02:
            self.changes.append(f"🔴 larger: JavaScript {rows[1][1]} → {rows[1][2]} ({rows[1][3]})")
        self.summary.append(["JavaScript on every page", *rows[0][1:]])
        body = table(["Size, compressed", "Before", "Now", "Change"], rows) + "\n\n"
        chunks = sorted(new["chunks"].items(), key=lambda item: -item[1])[:10]
        body += details("Largest JavaScript files", table(
            ["File", "Before", "Now"], [[cell(name), size(old["chunks"].get(name, 0)), size(value)] for name, value in chunks])) + "\n"

        baseline, current = load_rounds(folder, "baseline"), load_rounds(folder, "current")
        if not baseline or not current:
            self.problems.append("The page benchmark did not finish. See the log of the `frontend` job.")
        else:
            rows = []
            load = [[statistics.median(r[name]["lcpMs"] for r in side) for name in current[0] if all(name in r for r in baseline)] for side in (baseline, current)]
            old, new = (typical(side) for side in load)
            if old and new:
                self.summary.append(["Page load, typical page", f"{old:.0f} ms", f"{new:.0f} ms", change(old, new)])
            for name in current[0]:
                medians, verdicts = [], []
                for key, delta in (("lcpMs", 100), ("blockingMs", 100)):
                    sides = [[r[name][key] for r in side if name in r] for side in (baseline, current)]
                    pair = [statistics.median(side) if side else 0 for side in sides]
                    medians += pair
                    verdict = compare(*sides, min_delta=delta)
                    if verdict:
                        verdicts.append(verdict)
                        self.changes.append(f"{verdict}: page `{name}` {key.removesuffix('Ms')} {pair[0]:.0f} → {pair[1]:.0f} ms")
                now, before = ({e for r in side if name in r for e in r[name]["errors"]} for side in (current, baseline))
                for error in sorted(now - before):
                    self.problems.append(f"page `{name}`, new error: {cell(error)}")
                for error in sorted(now & before):
                    self.warnings.append(f"page `{name}`: {cell(error)} (also in the baseline)")
                dom_nodes = [r[name]["domNodes"] for r in current if name in r and "domNodes" in r[name]]
                dom_text = f"{statistics.median(dom_nodes):.0f}" if dom_nodes else "—"
                rows.append([name, *(f"{m:.0f}" for m in medians), size(statistics.median(r[name]["heapBytes"] for r in current)),
                             dom_text, str(statistics.median(r[name]["requests"] for r in current)), " ".join(sorted(set(verdicts)))])
            rows.sort(key=lambda row: -int(row[2]))
            body += "Cold load in Chromium, median of all rounds, slowest first. Times in ms.\n\n"
            body += table(["Page", "LCP before", "LCP now", "Blocked before", "Blocked now", "Memory", "DOM nodes", "Requests", ""], rows)
            body += "\n\nLCP is when the main content is visible. Blocked is how long the page could not react to input.\n\n"
        body += self.image("browser-logs", "Browser CPU time of the logs page")
        if self.images:
            before_pages = {os.path.basename(p)[len("before."):-len(".png")] for p in glob.glob(os.path.join(folder, "before.*.png"))}
            after_pages = {os.path.basename(p)[len("after."):-len(".png")] for p in glob.glob(os.path.join(folder, "after.*.png"))}
            shared_pages = sorted(before_pages & after_pages)
            if shared_pages:
                shot_rows = [
                    [
                        f"`{page}`",
                        f"[![before {page}]({self.images}/before.{page}.png)]({self.images}/before.{page}.png)",
                        f"[![after {page}]({self.images}/after.{page}.png)]({self.images}/after.{page}.png)",
                    ]
                    for page in shared_pages
                ]
                body += "\n" + details("Before / after screenshots", table(["Page", "Before", "After"], shot_rows, ["---", "---", "---"]))
        self.sections.append(("Frontend", body))

    def micro(self, folder):
        text = read(folder, "benchstat.txt")
        if not text:
            self.problems.append("The Go benchmarks did not finish. See the log of the `micro` job.")
            return
        body = "`~` means no statistically significant change.\n\n" + details("benchstat", f"```\n{text.strip()}\n```")
        self.sections.append(("Go benchmarks", body))

    def render(self, baseline, current, run=None, names=("the baseline", "this version")):
        before, now = (f"{name} (`{commit[:9]}`)" for name, commit in zip(names, (baseline, current)))
        lines = [MARKER, "## Performance report", "", f"**Before** is {before}, **now** is {now}. Both ran on the same machine with the same data."
                 + (f" [Full run, with interactive flame graphs in the artifacts]({run})." if run else ""), ""]
        if self.summary:
            lines += [table(["", "Before", "Now", "Change"], self.summary), ""]
        for title, items in (("❌ Problems", self.problems), ("Changes", self.changes), ("⚠️ Worth a look", self.warnings)):
            if items:
                unique = list(dict.fromkeys(items))
                lines += [f"### {title}", "", *(f"- {item}" for item in unique[:20])]
                if len(unique) > 20:
                    lines.append(f"- and {len(unique) - 20} more")
                lines.append("")
        if not self.problems and not self.changes:
            lines += ["✅ No errors, and no clear change in performance.", ""]
        text = "\n".join(lines) + "\n"
        for title, body in self.sections:
            section = f"### {title}\n\n{body}\n\n"
            if len(text) + len(section) > LIMIT:
                text += f"### {title}\n\nToo long for a comment. See the artifacts of the run.\n\n"
            else:
                text += section
        return text


# A new server has no dashboards, rules, or saved views, and one search looks for text that is not there.
EMPTY_IS_FINE = {"dashboards: list", "alerts: list rules", "saved views: list", "logs: rare text search"}


def server_errors(log):
    """Count the messages that a server logged with level ERROR."""
    messages = {}
    for line in log.splitlines():
        try:
            entry = json.loads(line)
        except ValueError:
            if line.startswith(("panic:", "fatal error:")):
                messages[line] = messages.get(line, 0) + 1
            continue
        if isinstance(entry, dict) and str(entry.get("level", "")).upper() == "ERROR":
            message = str(entry.get("msg") or entry.get("message") or line)
            messages[message] = messages.get(message, 0) + 1
    return messages


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("results")
    parser.add_argument("--baseline", required=True)
    parser.add_argument("--current", required=True)
    parser.add_argument("--baseline-name", default="the baseline")
    parser.add_argument("--current-name", default="this version")
    parser.add_argument("--images")
    parser.add_argument("--run")
    parser.add_argument("--output")
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()

    report = Report(args.images)
    for part in ("system", "frontend", "micro"):
        getattr(report, part)(os.path.join(args.results, part))
    text = report.render(args.baseline, args.current, args.run, (args.baseline_name, args.current_name))
    if args.output:
        with open(args.output, "w", encoding="utf-8") as file:
            file.write(text)
    else:
        print(text)
    if args.check and report.problems:
        print("\n".join(report.problems), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
