import {
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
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
