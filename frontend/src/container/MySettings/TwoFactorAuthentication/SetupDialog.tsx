import { useCallback, useMemo } from 'react';
import { useQueryClient } from 'react-query';
import { Button } from '@signozhq/ui/button';
import { Dialog } from '@signozhq/ui/dialog';
import {
	invalidateGetMyFactorTOTP,
	useConfirmMyFactorTOTP,
	useCreateMyFactorTOTP,
} from 'api/generated/services/users';

import ConfirmForm from './ConfirmForm';
import PasswordForm from './PasswordForm';
import RecoveryCodes from './RecoveryCodes';
import { TwoFactorDialogProps } from './types';
import { getTwoFactorErrors } from './utils';

const PASSWORD_FORM_ID = 'two-factor-setup-password';
const CONFIRM_FORM_ID = 'two-factor-setup-confirm';

function SetupDialog({ open, onClose }: TwoFactorDialogProps): JSX.Element {
	const queryClient = useQueryClient();
	const {
		mutate: create,
		data: createData,
		error: createError,
		isLoading: isCreating,
		reset: resetCreate,
	} = useCreateMyFactorTOTP();
	const {
		mutate: confirm,
		data: confirmData,
		error: confirmError,
		isLoading: isConfirming,
		reset: resetConfirm,
	} = useConfirmMyFactorTOTP({
		mutation: {
			onSuccess: () => invalidateGetMyFactorTOTP(queryClient),
		},
	});

	const setup = createData?.data;
	const recoveryCodes = confirmData?.data.recoveryCodes;
	const createErrors = useMemo(
		() => getTwoFactorErrors(createError),
		[createError],
	);
	const confirmErrors = useMemo(
		() => getTwoFactorErrors(confirmError),
		[confirmError],
	);

	const handleClose = useCallback((): void => {
		// Closing now would lose the recovery codes in the response.
		if (isConfirming) {
			return;
		}
		onClose();
		resetCreate();
		resetConfirm();
	}, [isConfirming, onClose, resetConfirm, resetCreate]);

	const handlePassword = useCallback(
		(password: string): void => create({ data: { password } }),
		[create],
	);

	const handleCode = useCallback(
		(code: string): void => confirm({ data: { code } }),
		[confirm],
	);

	if (recoveryCodes) {
		return (
			<Dialog
				title="Save your recovery codes"
				open={open}
				onClose={(reason): void => {
					if (reason !== 'outside-press') {
						handleClose();
					}
				}}
				testId="two-factor-setup-dialog"
				footerSuffix={
					<Button
						variant="solid"
						color="primary"
						size="md"
						onClick={handleClose}
						testId="two-factor-done-btn"
					>
						I saved the codes
					</Button>
				}
			>
				<RecoveryCodes recoveryCodes={recoveryCodes} />
			</Dialog>
		);
	}

	return (
		<Dialog
			title="Turn on two-factor authentication"
			description={
				setup
					? 'Scan the QR code with your authenticator app, then enter the code it shows.'
					: 'Enter your password to start.'
			}
			open={open}
			onClose={handleClose}
			testId="two-factor-setup-dialog"
			footerSuffix={
				<Button
					variant="solid"
					color="primary"
					size="md"
					type="submit"
					form={setup ? CONFIRM_FORM_ID : PASSWORD_FORM_ID}
					loading={isCreating || isConfirming}
					testId="two-factor-setup-submit-btn"
				>
					{setup ? 'Turn on' : 'Continue'}
				</Button>
			}
		>
			{setup ? (
				<ConfirmForm
					id={CONFIRM_FORM_ID}
					setup={setup}
					isLoading={isConfirming}
					errors={confirmErrors}
					onSubmit={handleCode}
				/>
			) : (
				<PasswordForm
					id={PASSWORD_FORM_ID}
					isLoading={isCreating}
					errors={createErrors}
					onSubmit={handlePassword}
				/>
			)}
		</Dialog>
	);
}

export default SetupDialog;
