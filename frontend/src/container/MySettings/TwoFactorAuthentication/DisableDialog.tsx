import { useCallback, useMemo } from 'react';
import { useQueryClient } from 'react-query';
import { Button } from '@signozhq/ui/button';
import { Dialog } from '@signozhq/ui/dialog';
import { toast } from '@signozhq/ui/toast';
import {
	invalidateGetMyFactorTOTP,
	useDisableMyFactorTOTP,
} from 'api/generated/services/users';

import { TwoFactorDialogProps, TwoFactorVerification } from './types';
import { getTwoFactorErrors } from './utils';
import VerificationForm from './VerificationForm';

const FORM_ID = 'two-factor-disable';

function DisableDialog({ open, onClose }: TwoFactorDialogProps): JSX.Element {
	const queryClient = useQueryClient();
	const {
		mutate: disable,
		error,
		isLoading,
		reset,
	} = useDisableMyFactorTOTP({
		mutation: {
			onSuccess: () => {
				toast.success('Two-factor authentication is off');
				onClose();
				return invalidateGetMyFactorTOTP(queryClient);
			},
		},
	});

	const errors = useMemo(() => getTwoFactorErrors(error), [error]);

	const handleClose = useCallback((): void => {
		onClose();
		reset();
	}, [onClose, reset]);

	const handleSubmit = useCallback(
		(verification: TwoFactorVerification): void =>
			disable({ data: verification }),
		[disable],
	);

	return (
		<Dialog
			title="Turn off two-factor authentication"
			description="Your password alone will be enough to sign in, and your recovery codes stop working."
			open={open}
			onClose={handleClose}
			testId="two-factor-disable-dialog"
			footerSuffix={
				<Button
					variant="solid"
					color="danger"
					size="md"
					type="submit"
					form={FORM_ID}
					loading={isLoading}
					testId="two-factor-disable-submit-btn"
				>
					Turn off
				</Button>
			}
		>
			<VerificationForm
				id={FORM_ID}
				isLoading={isLoading}
				errors={errors}
				onSubmit={handleSubmit}
			/>
		</Dialog>
	);
}

export default DisableDialog;
