import { useMemo } from 'react';
import { Columns3 } from '@signozhq/icons';
import { toast } from '@signozhq/ui/toast';
import { SavedviewtypesSourceDTO } from 'api/generated/services/sigNoz.schemas';
import { TelemetryFieldKey } from 'api/v5/v5';
import { PrettyViewAction } from 'periscope/components/PrettyView/PrettyView';
import { usePreferenceContext } from 'providers/preferences/context/PreferenceContextProvider';

import { LogDetailsAction } from '../constants';
import { buildLogColumn } from '../logAttributeActions.utils';

const isSameColumn = (a: TelemetryFieldKey, b: TelemetryFieldKey): boolean =>
	a.name === b.name && a.fieldContext === b.fieldContext;

const notify = (message: string): void => {
	toast.success(message, { position: 'top-right' });
};

export function useLogColumnActions(): PrettyViewAction[] {
	const { preferences, updateColumns } =
		usePreferenceContext()[SavedviewtypesSourceDTO.logs];
	const columns = preferences?.columns;

	return useMemo(() => {
		if (!columns) {
			return [];
		}

		const isShown = (column: TelemetryFieldKey): boolean =>
			columns.some((shown) => isSameColumn(shown, column));

		return [
			{
				key: LogDetailsAction.ADD_COLUMN,
				label: 'Add as column',
				icon: <Columns3 size={12} />,
				onClick: ({ fieldKeyPath, fieldValue }): void => {
					const column = buildLogColumn(fieldKeyPath, fieldValue);
					if (column) {
						updateColumns([...columns, column]);
						notify(`Column ${column.name} added`);
					}
				},
				shouldHide: (_key, fieldKeyPath): boolean => {
					const column = buildLogColumn(fieldKeyPath);
					return !column || isShown(column);
				},
			},
			{
				key: LogDetailsAction.REMOVE_COLUMN,
				label: 'Remove column',
				icon: <Columns3 size={12} />,
				onClick: ({ fieldKeyPath }): void => {
					const column = buildLogColumn(fieldKeyPath);
					if (column) {
						updateColumns(columns.filter((shown) => !isSameColumn(shown, column)));
						notify(`Column ${column.name} removed`);
					}
				},
				shouldHide: (_key, fieldKeyPath): boolean => {
					const column = buildLogColumn(fieldKeyPath);
					return !column || !isShown(column);
				},
			},
		];
	}, [columns, updateColumns]);
}
