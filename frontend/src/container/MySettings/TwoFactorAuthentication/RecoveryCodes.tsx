import { useCallback } from 'react';
import { Copy, Download, SolidAlertTriangle } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Callout } from '@signozhq/ui/callout';
import { Typography } from '@signozhq/ui/typography';
import { downloadFile } from 'lib/exportData/downloadFile';

import { RECOVERY_CODES_FILE_NAME } from './constants';
import { useCopyWithToast } from './useCopyWithToast';

import styles from './TwoFactorAuthentication.module.scss';

interface RecoveryCodesProps {
	recoveryCodes: string[];
}

function RecoveryCodes({ recoveryCodes }: RecoveryCodesProps): JSX.Element {
	const handleCopy = useCopyWithToast(
		recoveryCodes.join('\n'),
		'Recovery codes copied to clipboard',
	);

	const handleDownload = useCallback(
		(): void =>
			downloadFile(
				`${recoveryCodes.join('\n')}\n`,
				RECOVERY_CODES_FILE_NAME,
				'text/plain',
			),
		[recoveryCodes],
	);

	return (
		<div className={styles.stack}>
			<Callout
				color="warning"
				size="sm"
				icon={<SolidAlertTriangle />}
				testId="two-factor-recovery-codes-notice"
			>
				Save these codes now, they are not shown again. Each one signs you in once
				if you lose your authenticator app.
			</Callout>
			<ul
				className={styles.recoveryCodes}
				aria-label="Recovery codes"
				data-testid="two-factor-recovery-codes"
			>
				{recoveryCodes.map((code) => (
					<li key={code}>
						<Typography
							variant="code"
							size="base"
							weight="regular"
							color="main"
							as="code"
							textOverflow="wrap"
						>
							{code}
						</Typography>
					</li>
				))}
			</ul>
			<div className={styles.actions}>
				<Button
					variant="outlined"
					color="secondary"
					size="md"
					prefix={<Copy size={14} />}
					onClick={handleCopy}
					testId="two-factor-copy-codes-btn"
				>
					Copy
				</Button>
				<Button
					variant="outlined"
					color="secondary"
					size="md"
					prefix={<Download size={14} />}
					onClick={handleDownload}
					testId="two-factor-download-codes-btn"
				>
					Download
				</Button>
			</div>
		</div>
	);
}

export default RecoveryCodes;
