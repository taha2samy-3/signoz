import { SavedviewtypesSourceDTO } from 'api/generated/services/sigNoz.schemas';
import PageTitle from 'components/PageTitle/PageTitle';

import { SOURCE_PAGE_TITLE } from './constants';
import { useSavedViewFromUrl } from './hooks/useSavedViewFromUrl';

function SavedViewPageTitle({
	source,
}: {
	source: SavedviewtypesSourceDTO;
}): JSX.Element {
	const { view } = useSavedViewFromUrl();

	return (
		<PageTitle name={view?.spec.displayName} type={SOURCE_PAGE_TITLE[source]} />
	);
}

export default SavedViewPageTitle;
