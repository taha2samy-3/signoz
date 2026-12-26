import { useEffect, useMemo, useRef } from 'react';
import { SavedviewtypesSourceDTO } from 'api/generated/services/sigNoz.schemas';
import { PANEL_TYPES } from 'constants/queryBuilder';
import useOptionsMenu from 'container/OptionsMenu/useOptionsMenu';
import { useGetCompositeQueryParam } from 'hooks/queryBuilder/useGetCompositeQueryParam';
import { useQueryBuilder } from 'hooks/queryBuilder/useQueryBuilder';
import {
	hasPreferences,
	isPreferenceSourcePage,
} from 'providers/preferences/utils';
import { toAPIError } from 'utils/errorUtils';

import { UseActiveSavedViewResult } from '../types';
import { hasUnsavedViewChanges } from '../utils/hasUnsavedViewChanges';
import { useSavedViewFromUrl } from './useSavedViewFromUrl';

export function useActiveSavedView(
	source: SavedviewtypesSourceDTO,
): UseActiveSavedViewResult {
	const { viewKey, view, isLoading, isError, isReadDenied, error } =
		useSavedViewFromUrl();
	const { stagedQuery, panelType } = useQueryBuilder();

	const viewPanelType = panelType ?? PANEL_TYPES.LIST;
	const hasOptions = hasPreferences(source, viewPanelType);
	const { options } = useOptionsMenu({
		sourcePage: isPreferenceSourcePage(source)
			? source
			: SavedviewtypesSourceDTO.logs,
	});

	// The query builder stages the url query a render later. Until the ids
	// match, keep the last answer for this view; another view starts clean.
	const compositeQuery = useGetCompositeQueryParam();
	const isStagedQueryCurrent =
		!!stagedQuery && stagedQuery.id === compositeQuery?.id;
	const lastResult = useRef<{ viewId?: string; hasUnsavedChanges: boolean }>({
		hasUnsavedChanges: false,
	});

	const hasUnsavedChanges = useMemo((): boolean => {
		if (!view || isError) {
			return false;
		}
		if (!isStagedQueryCurrent) {
			return (
				lastResult.current.viewId === view.id &&
				lastResult.current.hasUnsavedChanges
			);
		}
		return hasUnsavedViewChanges({
			view,
			stagedQuery,
			panelType: viewPanelType,
			options: hasOptions ? options : undefined,
			sourcePage: source,
		});
	}, [
		view,
		isError,
		isStagedQueryCurrent,
		stagedQuery,
		viewPanelType,
		hasOptions,
		source,
		options,
	]);

	useEffect(() => {
		lastResult.current = { viewId: view?.id, hasUnsavedChanges };
	}, [view?.id, hasUnsavedChanges]);

	const errorMessage =
		viewKey && isError && error
			? toAPIError(error, '').getErrorMessage() || undefined
			: undefined;

	return {
		view,
		isLoading,
		isError: !!viewKey && (isError || isReadDenied),
		isReadDenied,
		errorMessage,
		hasUnsavedChanges,
	};
}
