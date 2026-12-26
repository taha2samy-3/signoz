import { ReactNode, useMemo } from 'react';
import { ChangeViewFunctionType } from 'hooks/useHandleExplorerTabChange';
import { DataViewer } from 'periscope/components/DataViewer';
import { ILog } from 'types/api/logs/log';

import { useLogAttributeActions } from './hooks/useLogAttributeActions';
import {
	aggregateAttributesResourcesToObject,
	buildPrettyViewData,
	getCollapsedText,
} from './utils';
import LogTextValue from './LogTextValue';

import './Overview.styles.scss';

interface OverviewProps {
	logData: ILog;
	isListViewPanel?: boolean;
	handleChangeSelectedView?: ChangeViewFunctionType;
	onApplyLogFilter?: (expression: string) => void;
}

function Overview({
	logData,
	isListViewPanel = false,
	handleChangeSelectedView,
	onApplyLogFilter,
}: OverviewProps): JSX.Element {
	const { actions, visibleActions } = useLogAttributeActions({
		handleChangeSelectedView,
		isListViewPanel,
		onApplyLogFilter,
	});

	const { prettyData, jsonString } = useMemo(() => {
		const raw = aggregateAttributesResourcesToObject(logData);
		return {
			prettyData: buildPrettyViewData(raw),
			jsonString: JSON.stringify(raw, null, 2),
		};
	}, [logData]);

	return (
		<div className="overview-container">
			<DataViewer
				data={prettyData}
				drawerKey="logs-details"
				fontSize={13}
				prettyViewProps={{
					showPinned: true,
					actions,
					visibleActions,
					renderLeafValue: (value, keyPath): ReactNode | undefined => {
						if (typeof value !== 'string') {
							return undefined;
						}
						const isBody = keyPath[keyPath.length - 1] === 'body';
						if (!isBody && getCollapsedText(value) === value) {
							return undefined;
						}
						return (
							<LogTextValue
								key={logData.id}
								text={value}
								isBody={isBody}
								testId={`log-text-value-${[...keyPath].reverse().join('.')}`}
							/>
						);
					},
				}}
				jsonString={jsonString}
			/>
		</div>
	);
}

Overview.defaultProps = {
	isListViewPanel: false,
	handleChangeSelectedView: undefined,
};

export default Overview;
