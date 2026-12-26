import { DataTypes } from 'types/api/queryBuilder/queryAutocompleteResponse';

export const MAX_TOOLTIP_CHARS = 300;

export const RESTRICTED_SELECTED_FIELDS = ['timestamp', 'id'];

// Top-level log fields that can be a column. `timestamp` and `body` always are.
export const TOP_LEVEL_COLUMN_FIELDS = [
	'severity_text',
	'severity_number',
	'trace_id',
	'span_id',
	'trace_flags',
];

// Fields that can be filtered on but not grouped by in the log details view.
export const RESTRICTED_GROUP_BY_FIELDS = ['body', 'trace_id'];

export const typeToArrayTypeMapper: { [key in DataTypes]: DataTypes } = {
	[DataTypes.String]: DataTypes.ArrayString,
	[DataTypes.Float64]: DataTypes.ArrayFloat64,
	[DataTypes.Int64]: DataTypes.ArrayInt64,
	[DataTypes.bool]: DataTypes.ArrayBool,
	[DataTypes.EMPTY]: DataTypes.EMPTY,
	[DataTypes.ArrayFloat64]: DataTypes.ArrayFloat64,
	[DataTypes.ArrayInt64]: DataTypes.ArrayInt64,
	[DataTypes.ArrayString]: DataTypes.ArrayString,
	[DataTypes.ArrayBool]: DataTypes.ArrayBool,
};
