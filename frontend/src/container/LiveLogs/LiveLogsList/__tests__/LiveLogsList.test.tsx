import { VirtuosoMockContext } from 'react-virtuoso';
import { LOCALSTORAGE } from 'constants/localStorage';
import { mockEventSource } from 'container/LiveLogs/LiveLogsContainer/__tests__/liveLogsTestUtils';
import { useEventSource } from 'providers/EventSource';
import {
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	within,
} from 'tests/test-utils';
import { ILog } from 'types/api/logs/log';

import LiveLogsList from '..';
import { ILiveLogsLog } from '../types';

jest.mock('providers/EventSource');
jest.mock('container/LogDetailedView/Overview', () => ({
	__esModule: true,
	default: ({ logData }: { logData: ILog }): JSX.Element => (
		<div data-testid="log-overview">{String(logData.body)}</div>
	),
}));

const makeEvent = (id: number): ILiveLogsLog => ({
	timestamp: id,
	data: [
		{
			id: `log-${id}`,
			timestamp: 1705311930000 * 1e6 + id,
			date: '2024-01-15T09:45:30Z',
			body: `message ${id}`,
			severityText: 'INFO',
			severityNumber: 9,
			traceFlags: 0,
			traceId: '',
			spanID: '',
			attributesString: {},
			attributesInt: {},
			attributesFloat: {},
			resources_string: {},
			scope_string: {},
			attributes_string: {},
			severity_text: 'INFO',
			severity_number: 9,
		},
	],
});

function List({ ids }: { ids: number[] }): JSX.Element {
	return (
		<VirtuosoMockContext.Provider value={{ viewportHeight: 300, itemHeight: 30 }}>
			<LiveLogsList logs={ids.map(makeEvent)} isLoading={false} />
		</VirtuosoMockContext.Provider>
	);
}

describe('LiveLogsList', () => {
	beforeEach(() => {
		localStorage.setItem(
			LOCALSTORAGE.LOGS_LIST_OPTIONS,
			JSON.stringify({ format: 'raw', selectColumns: [] }),
		);
		jest
			.mocked(useEventSource)
			.mockReturnValue(mockEventSource({ isPlaying: true, streamFilter: '' }));
	});

	afterEach(() => {
		localStorage.clear();
	});

	it.each([
		{ name: 'new logs arrive', ids: [5, 4, 3, 2, 1] },
		{ name: 'new logs push the open one off the list', ids: [9, 8, 7, 6, 5] },
	])('keeps the details of a log open when $name', async ({ ids }) => {
		const { rerender } = render(<List ids={[3, 2, 1]} />);
		await userEvent
			.setup(NO_DELAY_USER_EVENT)
			.click(screen.getByTestId('logs-raw-row-log-2'));
		expect(await screen.findByTestId('log-overview')).toHaveTextContent(
			'message 2',
		);

		rerender(<List ids={ids} />);

		expect(screen.getByTestId(`logs-raw-row-log-${ids[0]}`)).toBeInTheDocument();
		const drawer = within(screen.getByTestId('log-detail-drawer'));
		expect(drawer.getByTestId('log-overview')).toHaveTextContent('message 2');
	});
});
