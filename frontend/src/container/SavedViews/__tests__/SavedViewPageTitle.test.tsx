import { SavedviewtypesSourceDTO } from 'api/generated/services/sigNoz.schemas';
import ROUTES from 'constants/routes';
import { render, waitFor } from 'tests/test-utils';

import SavedViewPageTitle from '../SavedViewPageTitle';
import { mockSavedViewsApi } from './savedViewsApiMock';
import { makeView, viewUrl } from './savedViewsTestUtils';

describe('SavedViewPageTitle', () => {
	it('names the open view in the browser tab', async () => {
		const view = makeView({ id: 'view-1', displayName: 'Checkout errors' });
		mockSavedViewsApi([view]);

		render(
			<SavedViewPageTitle source={SavedviewtypesSourceDTO.traces} />,
			undefined,
			{ initialRoute: viewUrl(ROUTES.TRACES_EXPLORER, view) },
		);

		await waitFor(() =>
			expect(document.title).toBe('Checkout errors - Traces | SigNoz'),
		);
	});
});
