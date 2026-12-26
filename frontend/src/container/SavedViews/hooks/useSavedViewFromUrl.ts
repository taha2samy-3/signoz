import { useGetSavedView } from 'api/generated/services/saved-view';
import { useGetSavedViewParams } from 'hooks/saveViews/useGetSavedViewParams';
import { buildSavedViewReadPermission } from 'lib/authz/hooks/useAuthZ/permissions/saved-view.permissions';
import { useAuthZ } from 'lib/authz/hooks/useAuthZ/useAuthZ';

import { UseSavedViewFromUrlResult } from '../types';

export function useSavedViewFromUrl(): UseSavedViewFromUrlResult {
	const { viewKey } = useGetSavedViewParams();

	const { isLoading: isCheckingRead, deniedPermissions } = useAuthZ(
		[buildSavedViewReadPermission(viewKey)],
		{ enabled: !!viewKey },
	);
	const isReadDenied = !!viewKey && deniedPermissions.length > 0;
	const canFetch = !!viewKey && !isCheckingRead && !isReadDenied;

	const { data, isLoading, isError, error } = useGetSavedView(
		{ id: viewKey },
		{ query: { enabled: canFetch } },
	);

	return {
		viewKey,
		view: canFetch ? data?.data : undefined,
		isLoading: !!viewKey && (isCheckingRead || isLoading),
		isError,
		isReadDenied,
		error,
	};
}
