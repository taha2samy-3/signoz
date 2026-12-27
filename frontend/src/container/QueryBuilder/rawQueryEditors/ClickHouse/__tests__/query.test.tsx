import { fireEvent, render, screen } from 'tests/test-utils';
import { useQueryBuilder } from 'hooks/queryBuilder/useQueryBuilder';
import { IClickHouseQuery } from 'types/api/queryBuilder/queryBuilderData';

import ClickHouseQueryBuilder from '../query';

jest.mock('hooks/queryBuilder/useQueryBuilder');
jest.mock('@monaco-editor/react', () => ({
	__esModule: true,
	default: ({ height }: { height: string }): JSX.Element => (
		<div data-testid="mock-monaco-editor" data-height={height} />
	),
}));

const queryData: IClickHouseQuery = {
	name: 'A',
	query: 'SELECT 1',
	disabled: false,
	legend: '',
};

describe('ClickHouseQueryBuilder fullscreen', () => {
	beforeEach(() => {
		jest.mocked(useQueryBuilder).mockReturnValue({
			handleSetQueryItemData: jest.fn(),
			removeQueryTypeItemByIndex: jest.fn(),
		} as unknown as ReturnType<typeof useQueryBuilder>);
	});

	it('expands the editor and exits on Escape', () => {
		render(
			<ClickHouseQueryBuilder
				queryData={queryData}
				queryIndex={0}
				deletable={false}
			/>,
		);

		const container = screen.getByTestId('clickhouse-editor-container');
		const editor = screen.getByTestId('mock-monaco-editor');
		const toggle = screen.getByTestId('clickhouse-editor-fullscreen-btn');

		expect(container).toHaveAttribute('data-fullscreen', 'false');
		expect(editor).toHaveAttribute('data-height', '200px');

		fireEvent.click(toggle);
		expect(container).toHaveAttribute('data-fullscreen', 'true');
		expect(editor).toHaveAttribute('data-height', '75vh');
		expect(toggle).toHaveTextContent('Exit full screen');

		fireEvent.keyDown(window, { key: 'Escape' });
		expect(container).toHaveAttribute('data-fullscreen', 'false');
		expect(editor).toHaveAttribute('data-height', '200px');
	});
});
