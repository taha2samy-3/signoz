import { useCallback, useMemo, useState } from 'react';
import { ShieldOff } from '@signozhq/icons';
import { AlertDialog } from '@signozhq/ui/alert-dialog';
import { toast } from '@signozhq/ui/toast';
import { useDeleteUserFactorTOTP } from 'api/generated/services/users';
import { MemberRow } from 'components/MembersTable/MembersTable';
import AuthZButton from 'lib/authz/components/AuthZButton/AuthZButton';
import { buildResetPasswordPermission } from 'lib/authz/hooks/useAuthZ/permissions/user.permissions';
import { useErrorModal } from 'providers/ErrorModalProvider';
import { toAPIError } from 'utils/errorUtils';

interface RemoveTwoFactorButtonProps {
	member: MemberRow;
	disabledTooltip?: string;
}

function RemoveTwoFactorButton({
	member,
	disabledTooltip,
}: RemoveTwoFactorButtonProps): JSX.Element {
	const [isConfirmOpen, setIsConfirmOpen] = useState(false);
	const { showErrorModal } = useErrorModal();
	const { mutateAsync: removeTwoFactor } = useDeleteUserFactorTOTP({
		mutation: {
			onSuccess: () => {
				toast.success('Two-factor authentication removed');
			},
			onError: (error) => {
				showErrorModal(toAPIError(error));
			},
			onSettled: () => {
				setIsConfirmOpen(false);
			},
		},
	});

	const checks = useMemo(
		() => buildResetPasswordPermission(member.id),
		[member.id],
	);
	const openConfirm = useCallback((): void => setIsConfirmOpen(true), []);
	const closeConfirm = useCallback((): void => setIsConfirmOpen(false), []);
	const handleConfirm = useCallback(async (): Promise<void> => {
		await removeTwoFactor({ pathParams: { id: member.id } });
	}, [member.id, removeTwoFactor]);

	return (
		<>
			<AuthZButton
				disabledTooltip={disabledTooltip}
				size="md"
				onClick={openConfirm}
				testId="member-remove-two-factor-btn"
				variant="link"
				color="warning"
				checks={checks}
				prefix={<ShieldOff size={12} />}
			>
				Remove Two-Factor
			</AuthZButton>

			<AlertDialog
				open={isConfirmOpen}
				title="Remove Two-Factor"
				color="danger"
				confirmText="Remove Two-Factor"
				onConfirm={handleConfirm}
				onCancel={closeConfirm}
				testId="member-remove-two-factor"
			>
				<strong>{member.name || member.email}</strong> will sign in with the
				password alone until they turn two-factor authentication on again. Do this
				only if they lost their authenticator app and their recovery codes.
			</AlertDialog>
		</>
	);
}

export default RemoveTwoFactorButton;
