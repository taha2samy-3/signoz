import { existsSync, readFileSync } from 'node:fs';
import path from 'node:path';

const FRONTEND_ROOT = path.resolve(__dirname, '../..');

describe('self-hosted fonts', () => {
	it('does not load Google Fonts CDN from index.html or styles.scss', () => {
		const indexHtml = readFileSync(
			path.join(FRONTEND_ROOT, 'index.html'),
			'utf8',
		);
		const stylesScss = readFileSync(
			path.join(FRONTEND_ROOT, 'src/styles.scss'),
			'utf8',
		);

		expect(indexHtml).not.toMatch(/fonts\.googleapis\.com|fonts\.gstatic\.com/);
		expect(stylesScss).not.toMatch(/fonts\.googleapis\.com|fonts\.gstatic\.com/);
		expect(indexHtml).toContain('href="fonts.css"');
	});

	it('references existing local font files from public/fonts.css', () => {
		const fontsCss = readFileSync(
			path.join(FRONTEND_ROOT, 'public/fonts.css'),
			'utf8',
		);
		const matches = [...fontsCss.matchAll(/url\(['"]([^'"]+)['"]\)/g)];

		expect(matches.length).toBeGreaterThanOrEqual(3);
		for (const [, relPath] of matches) {
			expect(existsSync(path.join(FRONTEND_ROOT, 'public', relPath))).toBe(true);
		}
	});
});
