import { initialQueriesMap, PANEL_TYPES } from 'constants/queryBuilder';

import { getExportQueryData, getQueryByPanelType } from '../explorerUtils';

const page = (params: { page: number; cursor?: string }): unknown =>
	getQueryByPanelType(initialQueriesMap.logs, PANEL_TYPES.LIST, {
		...params,
		pageSize: 100,
	})?.builder.queryData[0];

describe('logs explorer paging', () => {
	it('uses the cursor in place of the offset', () => {
		expect(page({ page: 3, cursor: 'after-page-2' })).toMatchObject({
			cursor: 'after-page-2',
			offset: 0,
			pageSize: 100,
		});
	});

	it('falls back to the offset for an order the cursor cannot continue', () => {
		expect(page({ page: 3 })).toMatchObject({ offset: 200, pageSize: 100 });
	});

	it('exports the query from its first row, not from the page being read', () => {
		const pageThree = getQueryByPanelType(
			initialQueriesMap.logs,
			PANEL_TYPES.LIST,
			{ page: 3, pageSize: 100, cursor: 'after-page-2' },
		);

		const exported = getExportQueryData(pageThree, PANEL_TYPES.LIST);

		expect(exported?.builder.queryData[0].offset).toBe(0);
		expect(exported?.builder.queryData[0]).not.toHaveProperty('cursor');
	});
});
