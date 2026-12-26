import { Helmet } from 'react-helmet-async';

interface PageTitleProps {
	name?: string;
	type: string;
}

// Overrides the route title of AppLayout while mounted. The name goes first: a
// narrow browser tab shows only the start.
function PageTitle({ name, type }: PageTitleProps): JSX.Element | null {
	if (!name) {
		return null;
	}

	return (
		<Helmet>
			<title>{`${name} - ${type} | SigNoz`}</title>
		</Helmet>
	);
}

export default PageTitle;
