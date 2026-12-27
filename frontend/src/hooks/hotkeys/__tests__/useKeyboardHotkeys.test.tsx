import { useEffect } from 'react';
import { fireEvent, render } from '@testing-library/react';
import userEvent from '@testing-library/user-event';

import {
	KeyboardHotkeysProvider,
	useKeyboardHotkeys,
} from '../useKeyboardHotkeys';

jest.mock('../../../providers/cmdKProvider', () => ({
	useCmdK: (): { open: boolean } => ({
		open: false,
	}),
}));

function TestComponentWithRegister({
	handleShortcut,
}: {
	handleShortcut: () => void;
}): JSX.Element {
	const { registerShortcut } = useKeyboardHotkeys();

	useEffect(() => {
		registerShortcut('a', handleShortcut);
	}, [registerShortcut, handleShortcut]);

	return <span>Test Component</span>;
}

function TestComponentWithDeRegister({
	handleShortcut,
}: {
	handleShortcut: () => void;
}): JSX.Element {
	const { registerShortcut, deregisterShortcut } = useKeyboardHotkeys();

	useEffect(() => {
		registerShortcut('b', handleShortcut);
		deregisterShortcut('b');
	}, [registerShortcut, deregisterShortcut, handleShortcut]);

	return <span>Test Component</span>;
}

describe('KeyboardHotkeysProvider', () => {
	it('registers and triggers shortcuts correctly', async () => {
		const handleShortcut = jest.fn();
		const user = userEvent.setup();

		render(
			<KeyboardHotkeysProvider>
				<TestComponentWithRegister handleShortcut={handleShortcut} />
			</KeyboardHotkeysProvider>,
		);

		// fires on keyup
		await user.keyboard('{a}');

		expect(handleShortcut).toHaveBeenCalledTimes(1);
	});

	it('does not trigger deregistered shortcuts', async () => {
		const handleShortcut = jest.fn();
		const user = userEvent.setup();

		render(
			<KeyboardHotkeysProvider>
				<TestComponentWithDeRegister handleShortcut={handleShortcut} />
			</KeyboardHotkeysProvider>,
		);

		await user.keyboard('{b}');

		expect(handleShortcut).not.toHaveBeenCalled();
	});

	it('ignores keydown events dispatched on document itself', () => {
		const handleShortcut = jest.fn() as jest.MockedFunction<() => void>;

		render(
			<KeyboardHotkeysProvider>
				<TestComponentWithRegister handleShortcut={handleShortcut} />
			</KeyboardHotkeysProvider>,
		);

		expect(() =>
			document.dispatchEvent(new KeyboardEvent('keydown', { key: 'a' })),
		).not.toThrow();
		document.dispatchEvent(new KeyboardEvent('keyup', { key: 'a' }));

		expect(handleShortcut).not.toHaveBeenCalled();
	});

	it('ignores keydown events inside contenteditable elements', () => {
		const handleShortcut = jest.fn();

		const { getByTestId } = render(
			<KeyboardHotkeysProvider>
				<>
					<TestComponentWithRegister handleShortcut={handleShortcut} />
					<div contentEditable suppressContentEditableWarning data-testid="editable">
						<span data-testid="editable-child">text</span>
					</div>
				</>
			</KeyboardHotkeysProvider>,
		);

		fireEvent.keyDown(getByTestId('editable'), { key: 'a' });
		fireEvent.keyUp(getByTestId('editable'), { key: 'a' });
		expect(handleShortcut).not.toHaveBeenCalled();

		fireEvent.keyDown(getByTestId('editable-child'), { key: 'a' });
		fireEvent.keyUp(getByTestId('editable-child'), { key: 'a' });
		expect(handleShortcut).not.toHaveBeenCalled();
	});

	it('still triggers shortcuts on contenteditable="false" elements', () => {
		const handleShortcut = jest.fn();

		const { getByTestId } = render(
			<KeyboardHotkeysProvider>
				<>
					<TestComponentWithRegister handleShortcut={handleShortcut} />
					<div contentEditable={false} data-testid="non-editable">
						text
					</div>
				</>
			</KeyboardHotkeysProvider>,
		);

		fireEvent.keyDown(getByTestId('non-editable'), { key: 'a' });
		fireEvent.keyUp(getByTestId('non-editable'), { key: 'a' });
		expect(handleShortcut).toHaveBeenCalledTimes(1);
	});
});
