"""Tests for the benchmark tools. Run: python3 -m unittest discover -s scripts/bench -p '*_test.py'"""

import json
import pathlib
import tempfile
import unittest

import bundle_size
import fold
import integration_report
import report

RAW_MEMORY_PROFILE = """\
PeriodType: space bytes
Period: 524288
Samples:
alloc_objects/count alloc_space/bytes[dflt] inuse_objects/count inuse_space/bytes
          2        100          0          0: 1 2
                bytes:[50]
          1         30          7          9: 3 2
          4         60          0          0: 1 2
Locations
     1: 0x65 M=1 example.com/app.(*Cache).Get /src/cache.go:21:0 s=20
             example.com/app.lookup /src/cache.go:9:0 s=7
     2: 0x66 M=1 main.main /src/main.go:5:0 s=3
     3: 0x67 M=1 strings.Repeat /go/strings.go:1:0 s=1
Mappings
1: 0x40/0x50/0x0 /tmp/app
"""


def request(p50, digest="a", errors=None, empty=False, memory=1024**2):
    return {"allocBytes": memory, "requests": 10, "errors": errors, "p50Ms": p50, "p95Ms": p50 * 2, "p99Ms": p50 * 3, "hash": digest, "empty": empty}


class FoldTest(unittest.TestCase):
    def test_memory_profile(self):
        stacks = fold.fold(RAW_MEMORY_PROFILE.splitlines(), "alloc_space")
        self.assertEqual(stacks, {
            "main.main;example.com/app.lookup;example.com/app.(*Cache).Get": 160,
            "main.main;strings.Repeat": 30,
        })

    def test_selects_sample_type_and_drops_zeros(self):
        self.assertEqual(fold.fold(RAW_MEMORY_PROFILE.splitlines(), "inuse_space"), {"main.main;strings.Repeat": 9})

    def test_unknown_sample_type(self):
        with self.assertRaises(SystemExit):
            fold.fold(RAW_MEMORY_PROFILE.splitlines(), "cpu")


class CompareTest(unittest.TestCase):
    def test_clear_change(self):
        self.assertEqual(report.compare([10, 11, 10], [15, 16, 14]), report.SLOWER)
        self.assertEqual(report.compare([15, 16, 14], [10, 11, 10]), report.FASTER)

    def test_overlapping_rounds_are_noise(self):
        self.assertEqual(report.compare([10, 18, 10], [15, 16, 14]), report.SAME)

    def test_small_change_is_ignored(self):
        self.assertEqual(report.compare([100, 101, 100], [105, 106, 105]), report.SAME)
        self.assertEqual(report.compare([1.0, 1.0, 1.0], [1.5, 1.5, 1.5], min_delta=2), report.SAME)

    def test_single_round_is_not_enough(self):
        self.assertEqual(report.compare([10], [100]), report.SAME)


class SystemReportTest(unittest.TestCase):
    def build(self, baseline, current, log="", old_log=None):
        with tempfile.TemporaryDirectory() as folder:
            root = pathlib.Path(folder)
            for version, value in (("baseline", baseline), ("current", current)):
                for number in range(1, 4):
                    (root / f"{version}.{number}.json").write_text(json.dumps({"logs: newest": value}))
                    (root / f"{version}.{number}.process.json").write_text(json.dumps(
                        {"startupMs": 900, "peakMemoryBytes": 3 * 1024**2, "goroutinesBefore": 100, "goroutinesAfter": 101}))
            (root / "current.server.log").write_text(log)
            if old_log is not None:
                (root / "baseline.server.log").write_text(old_log)
            result = report.Report()
            result.system(folder)
            return result

    def test_no_change(self):
        result = self.build(request(20), request(20))
        self.assertEqual((result.problems, result.changes, result.warnings), ([], [], []))
        text = result.render("a" * 40, "b" * 40)
        self.assertTrue(text.startswith(report.MARKER))
        self.assertIn("No errors, and no clear change", text)
        self.assertIn("| Peak memory | 3.0 MB | 3.0 MB | +0% |  |", text)
        self.assertNotRegex(text, r"[^\n]\n### ")

    def test_slower_is_reported_but_is_not_a_problem(self):
        result = self.build(request(20), request(40))
        self.assertEqual(result.problems, [])
        self.assertIn("20.0 → 40.0 ms (+100%)", result.changes[0])

    def test_summary_names_both_versions(self):
        result = self.build(request(40, memory=2 * 1024**2), request(10, errors={"HTTP 500": 1}))
        self.assertEqual(result.summary, [
            ["Response time, typical request", "40.0 ms", "10.0 ms", "-75%"],
            ["Server memory per request, typical", "2.0 MB", "1.0 MB", "-50%"],
            ["Failed requests", "0", "3", ""],
        ])
        text = result.render("a" * 40, "b" * 40, names=("SigNoz v1", "pull request #7"))
        self.assertIn("**Before** is SigNoz v1 (`aaaaaaaaa`), **now** is pull request #7 (`bbbbbbbbb`)", text)
        self.assertLess(text.index("Response time, typical request"), text.index("### ❌ Problems"))

    def test_typical_weighs_fast_and_slow_requests_the_same(self):
        self.assertAlmostEqual(report.typical([1, 100]), 10)
        self.assertEqual(report.typical([]), 0)

    def test_memory_per_request(self):
        result = self.build(request(20, memory=2 * 1024**2), request(20, memory=1024**2))
        self.assertEqual(result.changes, ["🟢 less memory: `logs: newest` 2.0 MB → 1.0 MB per request (-50%)"])
        self.assertIn("| 2.0 MB | 1.0 MB |", result.render("a" * 40, "b" * 40))
        self.assertEqual(self.build(request(20, memory=1000), request(20, memory=9000)).changes, [])

    def test_changed_errors_in_the_server_log(self):
        old, new = ('{"level":"ERROR","msg":"%s"}' % message for message in ("database is closed", "disk full"))
        result = self.build(request(20), request(20), log=new, old_log=old)
        self.assertEqual(result.warnings, ["new error in the server log: disk full"])
        self.assertEqual(result.changes, ["🟢 no longer in the server log: database is closed"])
        self.assertEqual(self.build(request(20), request(20), log=old, old_log=old).warnings, [])

    def test_new_errors_are_a_problem(self):
        result = self.build(request(20), request(20, errors={"HTTP 500: a|b": 2}))
        self.assertIn("6 of 30 requests failed: HTTP 500: a\\|b", result.problems[0])

    def test_errors_that_the_baseline_has_too_are_a_warning(self):
        failing = request(20, errors={"timeout": 1})
        result = self.build(failing, failing)
        self.assertEqual(result.problems, [])
        self.assertIn("the baseline fails too", result.warnings[0])

    def test_different_data_is_a_problem(self):
        self.assertIn("different data", self.build(request(20, "a"), request(20, "b")).problems[0])

    def test_empty_response_is_a_warning(self):
        self.assertIn("no data", self.build(request(20, empty=True), request(20, empty=True)).warnings[0])

    def test_server_log(self):
        log = '{"level":"ERROR","msg":"x"}\n{"level":"INFO","msg":"y"}\nplain text\npanic: boom\n{"level":"ERROR","msg":"x"}'
        self.assertEqual(report.server_errors(log), {"x": 2, "panic: boom": 1})

    def test_missing_results_are_a_problem(self):
        result = report.Report()
        for part in ("system", "frontend", "micro"):
            getattr(result, part)("/does/not/exist")
        self.assertEqual(len(result.problems), 3)

    def test_comment_fits_the_limit(self):
        result = report.Report()
        result.sections = [("Big", "x" * report.LIMIT), ("Small", "y")]
        text = result.render("a" * 40, "b" * 40)
        self.assertLess(len(text), report.LIMIT)
        self.assertIn("### Small", text)


class FrontendReportTest(unittest.TestCase):
    def test_new_page_error_is_a_problem_and_known_one_is_not(self):
        page = {"lcpMs": 1000, "blockingMs": 200, "heapBytes": 1, "requests": 5}
        with tempfile.TemporaryDirectory() as folder:
            root = pathlib.Path(folder)
            for version, errors in (("baseline", ["known"]), ("current", ["known", "new"])):
                (root / f"{version}.size.json").write_text(json.dumps({"totals": {"js": 10, "css": 5}, "initial": 3, "chunks": {"a.js": 10}}))
                for number in range(1, 4):
                    (root / f"{version}.{number}.json").write_text(json.dumps({"logs": {**page, "errors": errors}}))
            result = report.Report()
            result.frontend(folder)
        self.assertEqual(result.problems, ["page `logs`, new error: new"])
        self.assertEqual(result.warnings, ["page `logs`: known (also in the baseline)"])

    def test_before_after_screenshots_are_embedded(self):
        page = {"lcpMs": 1000, "blockingMs": 200, "heapBytes": 1, "requests": 5, "errors": []}
        with tempfile.TemporaryDirectory() as folder:
            root = pathlib.Path(folder)
            for version in ("baseline", "current"):
                (root / f"{version}.size.json").write_text(json.dumps({"totals": {"js": 10, "css": 5}, "initial": 3, "chunks": {"a.js": 10}}))
                for number in range(1, 4):
                    (root / f"{version}.{number}.json").write_text(json.dumps({"logs": page}))
            (root / "before.logs.png").write_bytes(b"png")
            (root / "after.logs.png").write_bytes(b"png")
            result = report.Report(images="https://example.com/img")
            result.frontend(folder)
            text = result.render("a" * 40, "b" * 40)
        self.assertIn("Before / after screenshots", text)
        self.assertIn("https://example.com/img/before.logs.png", text)
        self.assertIn("https://example.com/img/after.logs.png", text)

    def test_screenshots_require_both_sides_and_dom_nodes_column_is_optional(self):
        page_with_nodes = {"lcpMs": 1000, "blockingMs": 200, "heapBytes": 1, "requests": 5, "domNodes": 1234, "errors": []}
        with tempfile.TemporaryDirectory() as folder:
            root = pathlib.Path(folder)
            for version in ("baseline", "current"):
                (root / f"{version}.size.json").write_text(json.dumps({"totals": {"js": 10, "css": 5}, "initial": 3, "chunks": {"a.js": 10}}))
                for number in range(1, 4):
                    (root / f"{version}.{number}.json").write_text(json.dumps({"logs": page_with_nodes}))
            (root / "before.logs.png").write_bytes(b"png")
            result = report.Report(images="https://example.com/img")
            result.frontend(folder)
            text = result.render("a" * 40, "b" * 40)
        self.assertNotIn("Before / after screenshots", text)
        self.assertIn("| 1234 |", text)


class BundleSizeTest(unittest.TestCase):
    def test_measure(self):
        with tempfile.TemporaryDirectory() as folder:
            root = pathlib.Path(folder)
            (root / "assets").mkdir()
            (root / "assets/index-AbCd1234.js").write_text("a" * 1000)
            (root / "assets/logs-Zz_-9876.js").write_text("b" * 1000)
            (root / "assets/index-AbCd1234.js.map").write_text("{}")
            (root / "index.html").write_text('<script src="/assets/index-AbCd1234.js"></script>')
            result = bundle_size.measure(folder)
        self.assertEqual(set(result["chunks"]), {"index.js", "logs.js"})
        self.assertEqual(result["totals"]["js"], sum(result["chunks"].values()))
        self.assertEqual(result["initial"], result["chunks"]["index.js"])


class IntegrationReportTest(unittest.TestCase):
    def test_parse_and_render_passing_and_failing_suites(self):
        with tempfile.TemporaryDirectory() as folder:
            root = pathlib.Path(folder)
            (root / "junit-querierlogs.xml").write_text(
                '<testsuite name="pytest" tests="3" failures="0" errors="0" skipped="1" time="4.2">'
                '<testcase classname="logs" name="test_ok"/>'
                '<testcase classname="logs" name="test_ok2"/>'
                '<testcase classname="logs" name="test_skip"><skipped/></testcase>'
                "</testsuite>"
            )
            (root / "junit-alertmanager.xml").write_text(
                '<testsuites><testsuite name="pytest" tests="2" failures="1" errors="0" skipped="0" time="8.5">'
                '<testcase classname="am" name="test_ok"/>'
                '<testcase classname="am" name="test_bad"><failure message="boom|bad">trace</failure></testcase>'
                "</testsuite></testsuites>"
            )
            parsed = [integration_report.parse_junit(str(p)) for p in sorted(root.glob("junit-*.xml"))]
            text, code = integration_report.render_report(parsed, run_url="https://example.com/run/1")
        self.assertEqual(code, 1)
        self.assertTrue(text.startswith(integration_report.MARKER))
        self.assertIn("`alertmanager` | ❌ | 1 | 1 | 0 | 0 | 8.5s", text)
        self.assertIn("`querierlogs` | ✅ | 2 | 0 | 0 | 1 | 4.2s", text)
        self.assertIn("boom\\|bad", text)
        self.assertIn("https://example.com/run/1", text)

    def test_empty_results_fails(self):
        text, code = integration_report.render_report([])
        self.assertEqual(code, 1)
        self.assertIn("No JUnit XML", text)

    def test_multiple_testsuites_and_truncation(self):
        with tempfile.TemporaryDirectory() as folder:
            root = pathlib.Path(folder)
            (root / "junit-multi.xml").write_text(
                "<testsuites>"
                '<testsuite name="a" tests="1" failures="0" errors="0" skipped="0" time="1.5">'
                '<testcase classname="c" name="t1"/>'
                "</testsuite>"
                '<testsuite name="b" tests="1" failures="0" errors="1" skipped="0" time="2.5">'
                '<testcase classname="c" name="t2"><error message="' + ("x" * 300) + '"/></testcase>'
                "</testsuite>"
                "</testsuites>"
            )
            parsed = integration_report.parse_junit(str(root / "junit-multi.xml"))
            text, code = integration_report.render_report([parsed])
        self.assertEqual(code, 1)
        self.assertEqual(parsed["passed"], 1)
        self.assertEqual(parsed["errors"], 1)
        self.assertEqual(parsed["duration"], 4.0)
        self.assertIn("`multi` | ❌ | 1 | 0 | 1 | 0 | 4.0s", text)

        huge = {
            "suite": "huge",
            "tests": 500,
            "passed": 0,
            "failures": 500,
            "errors": 0,
            "skipped": 0,
            "duration": 1.0,
            "failed_cases": [(f"pkg.test_{i}", "z" * 240) for i in range(500)],
        }
        big_text, big_code = integration_report.render_report([huge] * 20)
        self.assertEqual(big_code, 1)
        self.assertLess(len(big_text), integration_report.LIMIT)
        self.assertIn("Too long for a comment", big_text)

    def test_malformed_junit_xml_reports_error_in_main(self):
        with tempfile.TemporaryDirectory() as folder:
            root = pathlib.Path(folder)
            (root / "junit-broken.xml").write_text("<testsuite><unclosed")
            output = root / "out.md"
            import sys
            old_argv = sys.argv
            try:
                sys.argv = ["integration_report.py", str(root), "--output", str(output), "--check"]
                code = integration_report.main()
            finally:
                sys.argv = old_argv
            self.assertEqual(code, 1)
            self.assertIn("parse_error", output.read_text(encoding="utf-8"))


if __name__ == "__main__":
    unittest.main()
