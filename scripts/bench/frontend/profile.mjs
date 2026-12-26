// Converts a Chrome CPU profile to folded stacks for flamegraph.pl.

const IGNORED = new Set(['(root)', '(program)', '(idle)']);

/**
 * @param profile a profile from the Chrome DevTools protocol (Profiler.stop)
 * @param nameOf maps a call frame to the name to show
 * @returns a map from stack to microseconds
 */
export function foldProfile(profile, nameOf) {
	const nodes = new Map(profile.nodes.map((node) => [node.id, node]));
	const parents = new Map();
	for (const node of profile.nodes) {
		for (const child of node.children ?? []) {
			parents.set(child, node.id);
		}
	}

	const names = new Map();
	const nameFor = (node) => {
		if (!names.has(node.id)) {
			names.set(node.id, nameOf(node.callFrame).replaceAll(';', ':'));
		}
		return names.get(node.id);
	};

	const stacks = new Map();
	profile.samples.forEach((id, index) => {
		const micros = profile.timeDeltas[index];
		const leaf = nodes.get(id);
		if (micros <= 0 || !leaf || IGNORED.has(leaf.callFrame.functionName)) {
			return;
		}
		const frames = [];
		for (let node = leaf; node; node = nodes.get(parents.get(node.id))) {
			if (!IGNORED.has(node.callFrame.functionName)) {
				frames.push(nameFor(node));
			}
		}
		const stack = frames.reverse().join(';');
		stacks.set(stack, (stacks.get(stack) ?? 0) + micros);
	});
	return stacks;
}

/** Shortens a source path to the package or to the path inside src/. */
export function shortSource(source) {
	const module = source.match(/.*node_modules\/((?:@[^/]+\/)?[^/]+)/);
	if (module) {
		return module[1];
	}
	return source.replace(/^.*?\bsrc\//, '');
}
