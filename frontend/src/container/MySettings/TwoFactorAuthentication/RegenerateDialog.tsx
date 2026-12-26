import { useCallback, useMemo } from 'react';
import { useQueryClient } from 'react-query';
import { Button } from '@signozhq/ui/button';
import { Dialog } from '@signozhq/ui/dialog';
import {
	invalidateGetMyFactorTOTP,
	useRegenerateMyFactorTOTPRecoveryCodes,
} from 'api/generated/services/users';

import RecoveryCodes from './RecoveryCodes';
import { TwoFactorDialogProps, TwoFactorVerification } from './types';
import { getTwoFactorErrors } from './utils';
import VerificationForm from './VerificationForm';

const FORM_ID = 'two-factor-regenerate';

function RegenerateDialog({
	open,
	onClose,
}: TwoFactorDialogProps): JSX.Element {
	const queryClient = useQueryClient();
	const {
		mutate: regenerate,
		data,
		error,
		isLoading,
		reset,
	} = useRegenerateMyFactorTOTPRecoveryCodes({
		mutation: {
			onSuccess: () => invalidateGetMyFactorTOTP(queryClient),
		},
	});

	const recoveryCodes = data?.data.recoveryCodes;
	const errors = useMemo(() => getTwoFactorErrors(error), [error]);

	const handleClose = useCallback((): void => {
		// Closing now would lose the codes in the response.
		if (isLoading) {
			return;
		}
		onClose();
		reset();
	}, [isLoading, onClose, reset]);

	const handleSubmit = useCallback(
		(verification: TwoFactorVerification): void =>
			regenerate({ data: verification }),
		[regenerate],
	);

	return (
		<Dialog
			title={recoveryCodes ? 'Save your recovery codes' : 'New recovery codes'}
			description={
				recoveryCodes ? undefined : 'The codes you have now stop working.'
			}
			open={open}
			onClose={(reason): void => {
				if (!recoveryCodes || reason !== 'outside-press') {
					handleClose();
				}
			}}
			testId="two-factor-regenerate-dialog"
			footerSuffix={
				recoveryCodes ? (
					<Button
						variant="solid"
						color="primary"
						size="md"
						onClick={handleClose}
						testId="two-factor-done-btn"
					>
						I saved the codes
					</Button>
				) : (
					<Button
						variant="solid"
						color="primary"
						size="md"
						type="submit"
						form={FORM_ID}
						loading={isLoading}
						testId="two-factor-regenerate-submit-btn"
					>
						Make new codes
					</Button>
				)
			}
		>
			{recoveryCodes ? (
				<RecoveryCodes recoveryCodes={recoveryCodes} />
			) : (
				<VerificationForm
					id={FORM_ID}
					isLoading={isLoading}
					errors={errors}
					onSubmit={handleSubmit}
				/>
			)}
		</Dialog>
	);
}

export default RegenerateDialog;
