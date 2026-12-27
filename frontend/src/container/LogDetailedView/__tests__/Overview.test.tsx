import {
	act,
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
	within,
} from 'tests/test-utils';
import { ILog } from 'types/api/logs/log';

import { LOCALSTORAGE } from 'constants/localStorage';
import Overview from '../Overview';

// Pulls in Monaco, for the JSON tab only.
jest.mock('periscope/components/JsonView', () => ({
	__esModule: true,
	JsonView: (): null => null,
}));

const mockCopyToClipboard = jest.fn();
jest.mock('react-use', () => ({
	...jest.requireActual('react-use'),
	useCopyToClipboard: (): [unknown, jest.Mock] => [null, mockCopyToClipboard],
}));

const log: ILog = {
	id: 'log-1',
	timestamp: '2024-01-15T09:45:30Z',
	date: '2024-01-15T09:45:30Z',
	body: 'payment failed',
	severityText: 'ERROR',
	severityNumber: 17,
	traceFlags: 0,
	traceId: '',
	spanID: '',
	attributesString: {},
	attributesInt: {},
	attributesFloat: {},
	resources_string: { 'service.name': 'checkout' as never },
	scope_string: {},
	attributes_string: { 'http.route': '/pay' as never },
	severity_text: 'ERROR',
	severity_number: 17,
};

const PINNED_ROUTE = 'attributes.http.route';

async function pick(testId: string, item: string): Promise<void> {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);
	await user.click(screen.getByTestId(testId));
	await user.click(await screen.findByRole('menuitem', { name: item }));
}

describe('Overview pinned fields', () => {
	beforeEach(() => {
		localStorage.clear();
	});

	it('keeps a pinned field on top for the next log and after a reload', async () => {
		const { unmount } = render(<Overview logData={log} />);
		await pick(`pretty-view-actions-${PINNED_ROUTE}`, 'Pin field');
		unmount();

		render(
			<Overview
				logData={{ ...log, attributes_string: { 'http.route': '/cart' as never } }}
			/>,
		);

		expect(screen.getByTestId('pretty-view-pinned')).toHaveTextContent(
			`${PINNED_ROUTE}"/cart"`,
		);
	});

	it('filters by the real field from a pinned row', async () => {
		const onApplyLogFilter = jest.fn();
		render(<Overview logData={log} onApplyLogFilter={onApplyLogFilter} />);
		await pick(`pretty-view-actions-${PINNED_ROUTE}`, 'Pin field');

		const pinned = within(screen.getByTestId('pretty-view-pinned'));
		const user = userEvent.setup(NO_DELAY_USER_EVENT);
		await user.click(pinned.getByTestId(`pretty-view-actions-${PINNED_ROUTE}`));
		await user.click(
			await screen.findByRole('menuitem', { name: 'Filter for value' }),
		);

		expect(onApplyLogFilter).toHaveBeenCalledWith("http.route = '/pay'");
	});

	it('unpins with the keyboard', async () => {
		render(<Overview logData={log} />);
		await pick(`pretty-view-actions-${PINNED_ROUTE}`, 'Pin field');

		screen.getByTestId(`pretty-view-unpin-${PINNED_ROUTE}`).focus();
		await userEvent.setup(NO_DELAY_USER_EVENT).keyboard('{Enter}');

		expect(screen.queryByTestId('pretty-view-pinned')).not.toBeInTheDocument();
	});
});

describe('Overview columns', () => {
	const storedColumns = (): string[] =>
		JSON.parse(
			localStorage.getItem(LOCALSTORAGE.LOGS_LIST_OPTIONS) ?? '{}',
		).selectColumns.map(({ name }: { name: string }) => name);

	beforeEach(() => {
		localStorage.clear();
	});

	it('shows a field as a column of the list, and removes it again', async () => {
		render(<Overview logData={log} handleChangeSelectedView={jest.fn()} />);

		await pick('pretty-view-actions-resource.service.name', 'Add as column');
		expect(storedColumns()).toStrictEqual(['timestamp', 'body', 'service.name']);

		await pick('pretty-view-actions-resource.service.name', 'Remove column');
		expect(storedColumns()).toStrictEqual(['timestamp', 'body']);
	});

	it('offers no column where the list is not the explorer', async () => {
		render(<Overview logData={log} onApplyLogFilter={jest.fn()} />);

		await userEvent
			.setup(NO_DELAY_USER_EVENT)
			.click(screen.getByTestId('pretty-view-actions-resource.service.name'));

		await screen.findByRole('menuitem', { name: 'Filter for value' });
		expect(
			screen.queryByRole('menuitem', { name: 'Add as column' }),
		).not.toBeInTheDocument();
	});
});

describe('Overview long values', () => {
	const LINE = 'payment gateway returned 502 for order 48213\n';

	it('shows the start of a long body, and all of it on demand', async () => {
		const user = userEvent.setup(NO_DELAY_USER_EVENT);
		const body = `${LINE.repeat(40)}last line`;
		render(<Overview logData={{ ...log, body }} />);

		const value = screen.getByTestId('log-text-value-body');
		const toggle = screen.getByTestId('log-text-value-body-toggle');
		expect(value).not.toHaveTextContent('last line');
		expect(toggle).toHaveTextContent('Show all 1,809 characters');
		expect(toggle).toHaveAttribute('aria-expanded', 'false');

		await user.click(toggle);

		expect(value).toHaveTextContent('last line');
		expect(toggle).toHaveTextContent('Show less');
	});

	it('shortens a long attribute, such as a stack trace', () => {
		render(
			<Overview
				logData={{
					...log,
					attributes_string: {
						'exception.stacktrace': `${LINE.repeat(40)}last line` as never,
					},
				}}
			/>,
		);

		expect(
			screen.getByTestId('log-text-value-attributes.exception.stacktrace'),
		).not.toHaveTextContent('last line');
	});

	it('copies the full value while a long body is collapsed', async () => {
		mockCopyToClipboard.mockClear();
		const user = userEvent.setup(NO_DELAY_USER_EVENT);
		const body = `${LINE.repeat(40)}last line`;
		render(<Overview logData={{ ...log, body }} />);

		const copyButton = screen.getByTestId('log-text-value-body-copy');
		expect(copyButton).toHaveTextContent('Copy full value');

		await user.click(copyButton);

		expect(mockCopyToClipboard).toHaveBeenCalledWith(body);
		expect(copyButton).toHaveTextContent('Copied');
	});

	it('resets the copy label after 2 seconds and keeps copying when expanded', async () => {
		jest.useFakeTimers();
		try {
			mockCopyToClipboard.mockClear();
			const user = userEvent.setup({
				...NO_DELAY_USER_EVENT,
				advanceTimers: jest.advanceTimersByTime,
			});
			const body = `${LINE.repeat(40)}last line`;
			render(<Overview logData={{ ...log, body }} />);

			const copyButton = screen.getByTestId('log-text-value-body-copy');
			await user.click(copyButton);
			expect(copyButton).toHaveTextContent('Copied');

			act(() => {
				jest.advanceTimersByTime(2000);
			});
			await waitFor(() =>
				expect(copyButton).toHaveTextContent('Copy full value'),
			);

			await user.click(screen.getByTestId('log-text-value-body-toggle'));
			await user.click(copyButton);
			expect(mockCopyToClipboard).toHaveBeenLastCalledWith(body);
		} finally {
			jest.useRealTimers();
		}
	});

	it('leaves a short body alone', () => {
		render(<Overview logData={log} />);

		expect(screen.getByTestId('log-text-value-body')).toHaveTextContent(
			'payment failed',
		);
		expect(
			screen.queryByTestId('log-text-value-body-toggle'),
		).not.toBeInTheDocument();
		expect(
			screen.queryByTestId('log-text-value-body-copy'),
		).not.toBeInTheDocument();
	});
});
