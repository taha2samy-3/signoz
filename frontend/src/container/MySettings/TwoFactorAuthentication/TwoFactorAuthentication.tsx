import { useCallback, useState } from 'react';
import { CircleAlert } from '@signozhq/icons';
import { Badge } from '@signozhq/ui/badge';
import { Button } from '@signozhq/ui/button';
import { Callout } from '@signozhq/ui/callout';
import { Skeleton } from '@signozhq/ui/skeleton';
import { Typography } from '@signozhq/ui/typography';
import { useGetMyFactorTOTP } from 'api/generated/services/users';

import DisableDialog from './DisableDialog';
import RegenerateDialog from './RegenerateDialog';
import SetupDialog from './SetupDialog';
import { TwoFactorDialog } from './types';

import styles from './TwoFactorAuthentication.module.scss';

function TwoFactorAuthentication(): JSX.Element {
	const { data, isLoading, isError, refetch } = useGetMyFactorTOTP();
	const [openDialog, setOpenDialog] = useState<TwoFactorDialog | null>(null);

	const closeDialog = useCallback((): void => setOpenDialog(null), []);
	const openSetup = useCallback((): void => setOpenDialog('setup'), []);
	const openRegenerate = useCallback(
		(): void => setOpenDialog('regenerate'),
		[],
	);
	const openDisable = useCallback((): void => setOpenDialog('disable'), []);
	const retry = useCallback((): void => {
		void refetch();
	}, [refetch]);

	const factor = data?.data;

	return (
		<section className={styles.section} data-testid="two-factor-section">
			<div className={styles.header}>
				<Typography
					variant="paragraph"
					size="medium"
					weight="regular"
					color="main"
					as="h2"
					textOverflow="wrap"
				>
					Two-factor authentication
				</Typography>
				<Typography
					variant="paragraph"
					size="base"
					weight="regular"
					color="secondary"
					as="p"
					textOverflow="wrap"
				>
					Ask for a code from an authenticator app when you sign in with your
					password. Single sign-on does not ask for it.
				</Typography>
			</div>

			<div className={styles.card}>
				{isLoading && <Skeleton data-testid="two-factor-loading" />}

				{isError && !factor && (
					<div className={styles.stack}>
						<Callout
							color="danger"
							size="sm"
							icon={<CircleAlert />}
							testId="two-factor-load-error"
						>
							Could not load your two-factor settings.
						</Callout>
						<div className={styles.actions}>
							<Button
								variant="outlined"
								color="secondary"
								size="md"
								onClick={retry}
								testId="two-factor-retry-btn"
							>
								Try again
							</Button>
						</div>
					</div>
				)}

				{factor && (
					<div className={styles.row}>
						<div className={styles.status}>
							<Badge
								color={factor.enabled ? 'success' : 'secondary'}
								variant="outlined"
								testId="two-factor-status"
							>
								{factor.enabled ? 'On' : 'Off'}
							</Badge>
							{factor.enabled && (
								<Typography
									variant="paragraph"
									size="base"
									weight="regular"
									color="secondary"
									as="span"
									textOverflow="wrap"
									testId="two-factor-recovery-codes-remaining"
								>
									Recovery codes left: {factor.recoveryCodesRemaining}
								</Typography>
							)}
						</div>

						<div className={styles.actions}>
							{factor.enabled ? (
								<>
									<Button
										variant="outlined"
										color="secondary"
										size="md"
										onClick={openRegenerate}
										testId="two-factor-regenerate-btn"
									>
										New recovery codes
									</Button>
									<Button
										variant="link"
										color="danger"
										size="md"
										onClick={openDisable}
										testId="two-factor-disable-btn"
									>
										Turn off
									</Button>
								</>
							) : (
								<Button
									variant="outlined"
									color="secondary"
									size="md"
									onClick={openSetup}
									testId="two-factor-enable-btn"
								>
									Turn on
								</Button>
							)}
						</div>
					</div>
				)}
			</div>

			<SetupDialog open={openDialog === 'setup'} onClose={closeDialog} />
			<RegenerateDialog open={openDialog === 'regenerate'} onClose={closeDialog} />
			<DisableDialog open={openDialog === 'disable'} onClose={closeDialog} />
		</section>
	);
}

export default TwoFactorAuthentication;
