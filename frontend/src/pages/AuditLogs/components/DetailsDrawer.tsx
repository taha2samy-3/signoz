import { Badge } from '@signozhq/ui/badge';
import { Drawer } from '@signozhq/ui/drawer';
import { Typography } from '@signozhq/ui/typography';
import cx from 'classnames';
import LogStateIndicator from 'components/Logs/LogStateIndicator/LogStateIndicator';
import { FontSize } from 'container/OptionsMenu/types';
import { DataViewer } from 'periscope/components/DataViewer';
import { getBodyMessage } from 'lib/logs/logBody';
import { useIsBodyJsonEnabled } from 'hooks/logs/useIsBodyJsonEnabled';

import { DATE_TIME_FORMATS } from '@/constants/dateTimeFormats';
import ROUTES from '@/constants/routes';
import { AppLink } from '@/lib/router/AppLink';
import { useTimezone } from '@/providers/Timezone';

import { AuditLog } from '../types';
import { AUDIT_FIELD } from '../constants';
import {
	getAuditFieldDisplay,
	getColumnHeader,
	getOutcome,
	isServiceAccount,
} from '../utils';

import { CopyLinkButton } from './CopyLinkButton';
import { DetailsField } from './DetailsField';
import { OutcomeCell } from './QueryResultCells/OutcomeCell';

import styles from './DetailsDrawer.module.scss';
import { useLogNavigation } from '@/components/LogDetail/LogDetailsHeader/useLogNavigation';
import LogNavigation from '@/components/LogDetail/LogDetailsHeader/LogNavigation';
import { LogNavigationHint } from '@/components/LogDetail/LogNavigationHint/LogNavigationHint';
import { useArrowKeyNavigation } from '@/container/TracesExplorer/SpanDrawer/useArrowKeyNavigation';
import { useCloseOnOutsideClick } from '@/hooks/logs/useCloseOnOutsideClick';

function getResourceHref(
	kind: string | undefined,
	id: string | undefined,
): string | undefined {
	if (!kind || !id) {
		return undefined;
	}
	if (kind === 'dashboard') {
		return ROUTES.DASHBOARD.replace(':dashboardId', encodeURIComponent(id));
	}
	if (kind === 'role') {
		return ROUTES.ROLE_DETAILS.replace(':roleId', encodeURIComponent(id));
	}
	return undefined;
}

export const DetailsDrawer = ({
	logs,
	activeLog,
	handleCloseLogDetail,
	handleSetActiveLog,
	onScrollToLog,
}: {
	logs: AuditLog[];
	activeLog: AuditLog | null;
	handleSetActiveLog: (log: AuditLog) => void;
	handleCloseLogDetail: () => void;
	onScrollToLog: (logId: string) => void;
}): JSX.Element => {
	const { formatTimezoneAdjustedTimestamp } = useTimezone();
	const isBodyJsonEnabled = useIsBodyJsonEnabled();

	const { goToPrev, goToNext, isPrevDisabled, isNextDisabled } =
		useLogNavigation<AuditLog>({
			logs,
			activeLogId: activeLog?.id ?? '',
			onNavigateLog: handleSetActiveLog,
			onScrollToLog,
		});

	useCloseOnOutsideClick(activeLog !== null, handleCloseLogDetail);

	useArrowKeyNavigation({
		enabled: activeLog !== null,
		onNext: goToNext,
		onPrev: goToPrev,
	});

	return (
		<Drawer
			type="inspector"
			stack="overlay"
			open={activeLog !== null}
			onClose={handleCloseLogDetail}
			title={
				activeLog
					? formatTimezoneAdjustedTimestamp(
							activeLog.date,
							DATE_TIME_FORMATS.ISO_DATETIME_MS,
						)
					: ''
			}
			headerSuffix={
				<div className={styles.headerActions}>
					{activeLog && <CopyLinkButton logId={activeLog.id} />}
					<LogNavigation
						onNavigatePrev={goToPrev}
						onNavigateNext={goToNext}
						isPrevDisabled={isPrevDisabled}
						isNextDisabled={isNextDisabled}
					/>
				</div>
			}
			width="extra-wide"
			testId="audit-log-detail-drawer"
			closePosition="start"
		>
			{activeLog ? (
				<div className={styles.summary} data-testid="audit-log-detail-summary">
					<div className={styles.logLine} data-testid="audit-log-detail-body">
						<LogStateIndicator
							fontSize={FontSize.MEDIUM}
							severityText={activeLog.severity_text}
							severityNumber={activeLog.severity_number}
						/>
						<span className={styles.logText}>{getBodyMessage(activeLog.body)}</span>
					</div>
					<DetailsField
						label={getColumnHeader(AUDIT_FIELD.PRINCIPAL_EMAIL)}
						testId="audit-log-detail-principal"
					>
						<Typography
							variant="paragraph"
							size="base"
							weight="regular"
							color="secondary"
							as="span"
							textOverflow="wrap"
						>
							{getAuditFieldDisplay(
								activeLog,
								AUDIT_FIELD.PRINCIPAL_EMAIL,
								isBodyJsonEnabled,
							)}
						</Typography>
						{isServiceAccount(activeLog) && (
							<Badge variant="outlined" color="info" textTransform="none">
								BOT
							</Badge>
						)}
					</DetailsField>
					<DetailsField
						label={getColumnHeader(AUDIT_FIELD.OUTCOME)}
						testId="audit-log-detail-outcome"
					>
						<OutcomeCell outcome={getOutcome(activeLog)} />
					</DetailsField>
					<DetailsField
						label={getColumnHeader(AUDIT_FIELD.EVENT_NAME)}
						testId="audit-log-detail-event"
					>
						<span className={cx(styles.mono, styles.muted)}>
							{getAuditFieldDisplay(
								activeLog,
								AUDIT_FIELD.EVENT_NAME,
								isBodyJsonEnabled,
							)}
						</span>
					</DetailsField>
					<DetailsField
						label={getColumnHeader(AUDIT_FIELD.RESOURCE_KIND)}
						testId="audit-log-detail-resource"
					>
						<span className={cx(styles.mono, styles.muted)}>
							{getAuditFieldDisplay(
								activeLog,
								AUDIT_FIELD.RESOURCE_KIND,
								isBodyJsonEnabled,
							)}
						</span>
					</DetailsField>
					<DetailsField
						label={getColumnHeader(AUDIT_FIELD.RESOURCE_ID)}
						testId="audit-log-detail-resource-id"
					>
						{(() => {
							const resourceId = getAuditFieldDisplay(
								activeLog,
								AUDIT_FIELD.RESOURCE_ID,
								isBodyJsonEnabled,
							);
							const href = getResourceHref(
								activeLog.resource['signoz.resource.kind'],
								activeLog.resource['signoz.resource.id'],
							);
							return href ? (
								<AppLink to={href} className={cx(styles.mono, styles.muted)}>
									{resourceId}
								</AppLink>
							) : (
								<span className={cx(styles.mono, styles.muted)}>{resourceId}</span>
							);
						})()}
					</DetailsField>
					{activeLog.attributes['http.request.method'] && (
						<DetailsField
							label="Http Request"
							testId="audit-log-detail-http-request"
						>
							<span className={cx(styles.mono, styles.muted)}>
								{`${activeLog.attributes['http.request.method']} ${activeLog.attributes['http.route'] || activeLog.attributes['url.path'] || ''}${activeLog.attributes['http.response.status_code'] ? ` (${activeLog.attributes['http.response.status_code']})` : ''}`.trim()}
							</span>
						</DetailsField>
					)}
					{activeLog.attributes['client.address'] && (
						<DetailsField label="Client Address" testId="audit-log-detail-client-ip">
							<span className={cx(styles.mono, styles.muted)}>
								{activeLog.attributes['client.address']}
							</span>
						</DetailsField>
					)}
				</div>
			) : null}
			<div className={styles.dataViewer}>
				<DataViewer
					data={activeLog ? activeLog : {}}
					drawerKey="audit-log-detail"
					fontSize={13}
					jsonString={JSON.stringify(activeLog ?? {}, null, 2)}
				/>
			</div>
			{activeLog ? (
				<div className={styles.hint} data-testid="audit-log-detail-navigation-hint">
					<LogNavigationHint />
				</div>
			) : null}
		</Drawer>
	);
};
