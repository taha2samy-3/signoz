import assert from 'node:assert/strict';
import test from 'node:test';

import { foldProfile, shortSource } from './profile.mjs';

const frame = (functionName) => ({ functionName });
const nameOf = (callFrame) => callFrame.functionName;

test('foldProfile adds up time per stack and leaves out idle time', () => {
	const profile = {
		nodes: [
			{ id: 1, callFrame: frame('(root)'), children: [2, 4] },
			{ id: 2, callFrame: frame('render'), children: [3] },
			{ id: 3, callFrame: frame('format;date') },
			{ id: 4, callFrame: frame('(idle)') },
		],
		samples: [3, 2, 4, 3],
		timeDeltas: [100, 50, 900, 25],
	};
	assert.deepEqual(
		[...foldProfile(profile, nameOf)],
		[
			['render;format:date', 125],
			['render', 50],
		],
	);
});

test('shortSource', () => {
	assert.equal(
		shortSource('../../node_modules/.pnpm/a@1/node_modules/@scope/pkg/dist/x.js'),
		'@scope/pkg',
	);
	assert.equal(shortSource('../../node_modules/antd/es/x.js'), 'antd');
	assert.equal(shortSource('../../src/container/Logs/index.tsx'), 'container/Logs/index.tsx');
});
