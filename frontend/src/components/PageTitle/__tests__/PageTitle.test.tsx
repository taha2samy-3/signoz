import { Helmet } from 'react-helmet-async';
import enTitles from '../../../../public/locales/en/titles.json';
import ROUTES from 'constants/routes';
import { render, waitFor } from 'tests/test-utils';

import PageTitle from '../PageTitle';

const ROUTE_TITLE = 'Service Metrics | SigNoz';

function Page({ name }: { name?: string }): JSX.Element {
	return (
		<>
			<Helmet>
				<title>{ROUTE_TITLE}</title>
			</Helmet>
			<PageTitle name={name} type="Service" />
		</>
	);
}

describe('PageTitle', () => {
	it('names the page, and gives the route title back when the name is gone', async () => {
		const { rerender } = render(<Page name="checkout" />);
		await waitFor(() =>
			expect(document.title).toBe('checkout - Service | SigNoz'),
		);

		rerender(<Page />);
		await waitFor(() => expect(document.title).toBe(ROUTE_TITLE));
	});

	it('has a title for every route', () => {
		const untitled = Object.keys(ROUTES).filter((key) => !(key in enTitles));

		expect(untitled).toStrictEqual([]);
	});

	it('starts every route title with the page, not with the product', () => {
		const productFirst = Object.values(enTitles).filter((title) =>
			title.startsWith('SigNoz'),
		);

		expect(productFirst).toStrictEqual([]);
	});
});
