import { toast } from '@signozhq/ui/toast';
import { MemberRow } from 'components/MembersTable/MembersTable';
import { MemberStatus } from 'container/MembersSettings/utils';
import { buildResetPasswordPermission } from 'lib/authz/hooks/useAuthZ/permissions/user.permissions';
import {
	setupAuthzAdmin,
	setupAuthzDeny,
} from 'lib/authz/utils/authz-test-utils';
import { rest, server } from 'mocks-server/server';
import {
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
} from 'tests/test-utils';

import RemoveTwoFactorButton from '../RemoveTwoFactorButton';

const REMOVE_URL = '*/api/v2/users/:id/factor_totp';
const BUTTON = 'member-remove-two-factor-btn';

const member: MemberRow = {
	id: 'user-1',
	name: 'Alice Smith',
	email: 'alice@signoz.io',
	status: MemberStatus.Active,
	joinedOn: '1700000000000',
	updatedAt: '1710000000000',
};

async function clickAndConfirm(): Promise<void> {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);
	const button = await screen.findByTestId(BUTTON);
	await waitFor(() =>
		expect(button).not.toHaveAttribute('aria-disabled', 'true'),
	);
	await user.click(button);
	await user.click(
		await screen.findByTestId('member-remove-two-factor-confirm'),
	);
}

describe('RemoveTwoFactorButton', () => {
	beforeEach(() => {
		jest.spyOn(toast, 'success');
	});

	afterEach(() => {
		jest.restoreAllMocks();
		server.resetHandlers();
	});

	it('removes the factor of the member after the confirmation', async () => {
		let removedId: unknown;
		server.use(
			setupAuthzAdmin(),
			rest.delete(REMOVE_URL, (req, res, ctx) => {
				removedId = req.params.id;
				return res(ctx.status(204));
			}),
		);
		render(<RemoveTwoFactorButton member={member} />);

		await clickAndConfirm();

		await waitFor(() =>
			expect(toast.success).toHaveBeenCalledWith(
				'Two-factor authentication removed',
			),
		);
		expect(removedId).toBe('user-1');
	});

	it('shows the error when the member has not turned it on', async () => {
		server.use(
			setupAuthzAdmin(),
			rest.delete(REMOVE_URL, (_, res, ctx) =>
				res(
					ctx.status(404),
					ctx.json({
						status: 'error',
						error: {
							code: 'totp_not_found',
							message: 'two-factor codes are not turned on',
						},
					}),
				),
			),
		);
		render(<RemoveTwoFactorButton member={member} />);

		await clickAndConfirm();

		await expect(
			screen.findByText('two-factor codes are not turned on'),
		).resolves.toBeInTheDocument();
		expect(toast.success).not.toHaveBeenCalled();
	});

	it('is disabled without the permission to reset the password', async () => {
		server.use(setupAuthzDeny(...buildResetPasswordPermission(member.id)));
		render(<RemoveTwoFactorButton member={member} />);

		await waitFor(() =>
			expect(screen.getByTestId(BUTTON)).toHaveAttribute(
				'data-denied-permissions',
			),
		);
		expect(screen.getByTestId(BUTTON)).toHaveAttribute('aria-disabled', 'true');
	});
});
