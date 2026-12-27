// Opens the main pages in Chromium and records loading times and errors.
//
// Usage: node pages.mjs <output.json> <manifest.json> <access-token> <refresh-token> [build-dir]
//
// With a build directory, also writes a CPU profile of every page as folded
// stacks (<output>.<page>.folded), using the source maps of that build.

import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import path from 'node:path';

import { originalPositionFor, TraceMap } from '@jridgewell/trace-mapping';
import { chromium } from 'playwright';

import { foldProfile, shortSource } from './profile.mjs';

const [out, manifestPath, token, refreshToken, build] = process.argv.slice(2);
const manifest = JSON.parse(readFileSync(manifestPath, 'utf8'));
const base = 'http://127.0.0.1:8080';
const range = `startTime=${manifest.startMs}&endTime=${manifest.endMs}`;
const range6h = `startTime=${manifest.endMs - 6 * 3600 * 1000}&endTime=${manifest.endMs}`;

const PAGES = {
	home: '/home',
	services: `/services?${range}`,
	'service-details': `/services/frontend?${range}`,
	'service-map': `/service-map?${range}`,
	logs: `/logs/logs-explorer?${range}`,
	'logs-6h': `/logs/logs-explorer?${range6h}`,
	traces: `/traces-explorer?${range}`,
	'trace-details': `/trace/${manifest.largeTraceId}`,
	exceptions: `/exceptions?${range}`,
	metrics: `/metrics-explorer/summary?${range}`,
	'metrics-6h': `/metrics-explorer/summary?${range6h}`,
	dashboards: '/dashboard',
	alerts: '/alerts',
	settings: '/settings/org-settings',
};

const maps = new Map();
function nameOf(frame) {
	const plain = frame.functionName || '(anonymous)';
	if (!frame.url.startsWith(base)) {
		return plain;
	}
	const file = path.join(build, `${new URL(frame.url).pathname}.map`);
	if (!maps.has(file)) {
		maps.set(file, existsSync(file) ? new TraceMap(readFileSync(file, 'utf8')) : null);
	}
	const map = maps.get(file);
	const original = map && originalPositionFor(map, { line: frame.lineNumber + 1, column: Math.max(frame.columnNumber, 0) });
	return original?.source ? `${original.name || plain} (${shortSource(original.source)})` : plain;
}

const browser = await chromium.launch();
const results = {};
for (const [name, url] of Object.entries(PAGES)) {
	// A new context for every page, so that nothing is cached.
	const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
	await context.route((target) => target.origin !== base, (route) => route.abort());
	await context.addInitScript(
		([access, refresh]) => {
			localStorage.setItem('AUTH_TOKEN', access);
			localStorage.setItem('REFRESH_AUTH_TOKEN', refresh);
			localStorage.setItem('IS_LOGGED_IN', 'true');
			window.__bench = { lcp: 0, blocking: 0 };
			new PerformanceObserver((list) => {
				window.__bench.lcp = list.getEntries().at(-1).startTime;
			}).observe({ type: 'largest-contentful-paint', buffered: true });
			new PerformanceObserver((list) => {
				for (const task of list.getEntries()) {
					window.__bench.blocking += Math.max(0, task.duration - 50);
				}
			}).observe({ type: 'longtask', buffered: true });
		},
		[token, refreshToken],
	);

	const page = await context.newPage();
	const errors = new Set();
	page.on('pageerror', (error) => errors.add(`uncaught: ${error.message.slice(0, 200)}`));
	page.on('response', (response) => {
		if (response.status() >= 400) {
			errors.add(`HTTP ${response.status()}: ${response.request().method()} ${new URL(response.url()).pathname}`);
		}
	});

	const devtools = await context.newCDPSession(page);
	await devtools.send('Performance.enable');
	if (build) {
		await devtools.send('Profiler.enable');
		await devtools.send('Profiler.start');
	}

	let settled = true;
	const begin = Date.now();
	await page.goto(base + url, { waitUntil: 'load', timeout: 60000 });
	await page.waitForLoadState('networkidle', { timeout: 20000 }).catch(() => {
		settled = false;
	});
	const idleMs = Date.now() - begin;

	if (build) {
		const { profile } = await devtools.send('Profiler.stop');
		const lines = [...foldProfile(profile, nameOf)].map(([stack, micros]) => `${stack} ${micros}`);
		writeFileSync(`${out.replace(/\.json$/, '')}.${name}.folded`, `${lines.join('\n')}\n`);
	}

	const { metrics } = await devtools.send('Performance.getMetrics');
	const timing = await page.evaluate(() => ({
		...window.__bench,
		bytes: performance.getEntriesByType('resource').reduce((sum, entry) => sum + entry.encodedBodySize, 0),
		requests: performance.getEntriesByType('resource').length,
	}));
	const landed = new URL(page.url()).pathname;
	if (landed !== new URL(base + url).pathname) {
		errors.add(`redirected to ${landed}`);
	}
	const metricValue = (metricName) => metrics.find((metric) => metric.name === metricName)?.value ?? 0;
	results[name] = {
		lcpMs: timing.lcp,
		blockingMs: timing.blocking,
		idleMs,
		settled,
		heapBytes: metricValue('JSHeapUsedSize'),
		totalHeapBytes: metricValue('JSHeapTotalSize'),
		domNodes: metricValue('Nodes'),
		layouts: metricValue('LayoutCount'),
		scriptMs: metricValue('ScriptDuration') * 1000,
		bytes: timing.bytes,
		requests: timing.requests,
		errors: [...errors],
	};
	console.log(name, JSON.stringify(results[name]));
	await page.screenshot({ path: `${out.replace(/\.json$/, '')}.${name}.png` });
	await context.close();
}
await browser.close();
writeFileSync(out, JSON.stringify(results, null, 2));
