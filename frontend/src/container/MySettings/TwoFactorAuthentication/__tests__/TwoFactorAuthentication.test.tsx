import {
	TypesGettableFactorTOTPDTO,
	TypesGettableFactorTOTPSetupDTO,
} from 'api/generated/services/sigNoz.schemas';
import { downloadFile } from 'lib/exportData/downloadFile';
import { rest, server } from 'mocks-server/server';
import {
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
} from 'tests/test-utils';

import ConfirmForm from '../ConfirmForm';
import RecoveryCodes from '../RecoveryCodes';
import TwoFactorAuthentication from '../TwoFactorAuthentication';

const FACTOR_URL = '*/api/v2/users/me/factor_totp';
const PASSWORD_FIELD = 'two-factor-password-field';
const CODE_FIELD = 'two-factor-code-field';
const RECOVERY_CODES = ['AAAA-AAAA-AAAA-AAAA', 'BBBB-BBBB-BBBB-BBBB'];

const setup: TypesGettableFactorTOTPSetupDTO = {
	secret: 'JBSWY3DPEHPK3PXP',
	uri: 'otpauth://totp/SigNoz:jane@example.com?secret=JBSWY3DPEHPK3PXP',
};

const mockCopyToClipboard = jest.fn();
jest.mock('react-use', () => ({
	...jest.requireActual('react-use'),
	useCopyToClipboard: (): [{ value: undefined }, (text: string) => void] => [
		{ value: undefined },
		mockCopyToClipboard,
	],
}));

jest.mock('lib/exportData/downloadFile', () => ({ downloadFile: jest.fn() }));

function mockFactor(factor: TypesGettableFactorTOTPDTO): void {
	server.use(
		rest.get(FACTOR_URL, (_, res, ctx) =>
			res(ctx.json({ status: 'success', data: factor })),
		),
	);
}

function mockPost(
	path: string,
	status: number,
	body: Record<string, unknown>,
	onRequest?: (body: unknown) => void,
): void {
	server.use(
		rest.post(`${FACTOR_URL}${path}`, async (req, res, ctx) => {
			onRequest?.(await req.json());
			return res(ctx.status(status), ctx.json(body));
		}),
	);
}

const errorBody = (code: string, message: string): Record<string, unknown> => ({
	status: 'error',
	error: { code, message },
});

async function openDialog(testId: string): Promise<void> {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);
	render(<TwoFactorAuthentication />);
	await user.click(await screen.findByTestId(testId));
	await screen.findByTestId(PASSWORD_FIELD);
}

async function verify(submitTestId: string): Promise<void> {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);
	await user.type(screen.getByTestId(PASSWORD_FIELD), 'secret');
	await user.type(screen.getByTestId(CODE_FIELD), '123456');
	await user.click(screen.getByTestId(submitTestId));
}

describe('TwoFactorAuthentication', () => {
	beforeEach(() => {
		jest.clearAllMocks();
	});

	afterEach(() => {
		server.resetHandlers();
	});

	it('shows that two-factor authentication is off', async () => {
		mockFactor({ enabled: false, recoveryCodesRemaining: 0 });
		render(<TwoFactorAuthentication />);

		await expect(
			screen.findByTestId('two-factor-status'),
		).resolves.toHaveTextContent('Off');
		expect(screen.getByTestId('two-factor-enable-btn')).toBeInTheDocument();
		expect(
			screen.queryByTestId('two-factor-disable-btn'),
		).not.toBeInTheDocument();
	});

	it('shows how many recovery codes are left when it is on', async () => {
		mockFactor({ enabled: true, recoveryCodesRemaining: 7 });
		render(<TwoFactorAuthentication />);

		await expect(
			screen.findByTestId('two-factor-status'),
		).resolves.toHaveTextContent('On');
		expect(
			screen.getByTestId('two-factor-recovery-codes-remaining'),
		).toHaveTextContent('Recovery codes left: 7');
		expect(screen.queryByTestId('two-factor-enable-btn')).not.toBeInTheDocument();
	});

	it('loads the state again after an error', async () => {
		const user = userEvent.setup(NO_DELAY_USER_EVENT);
		server.use(
			rest.get(FACTOR_URL, (_, res, ctx) =>
				res(ctx.status(400), ctx.json(errorBody('invalid_input', 'no'))),
			),
		);
		render(<TwoFactorAuthentication />);
		const retry = await screen.findByTestId('two-factor-retry-btn');

		mockFactor({ enabled: false, recoveryCodesRemaining: 0 });
		await user.click(retry);

		await expect(
			screen.findByTestId('two-factor-status'),
		).resolves.toHaveTextContent('Off');
	});

	it('turns on with the password and a code, and then shows the recovery codes', async () => {
		const user = userEvent.setup(NO_DELAY_USER_EVENT);
		const requests: unknown[] = [];
		mockFactor({ enabled: false, recoveryCodesRemaining: 0 });
		mockPost('', 201, { status: 'success', data: setup }, (body) =>
			requests.push(body),
		);
		mockPost(
			'/confirm',
			200,
			{ status: 'success', data: { recoveryCodes: RECOVERY_CODES } },
			(body) => requests.push(body),
		);
		await openDialog('two-factor-enable-btn');

		await user.type(screen.getByTestId(PASSWORD_FIELD), 'secret{Enter}');
		await user.type(await screen.findByTestId(CODE_FIELD), '123456{Enter}');

		await expect(
			screen.findByTestId('two-factor-recovery-codes'),
		).resolves.toHaveTextContent(RECOVERY_CODES.join(''));
		expect(requests).toStrictEqual([{ password: 'secret' }, { code: '123456' }]);
	});

	it('shows a wrong password under the password', async () => {
		const user = userEvent.setup(NO_DELAY_USER_EVENT);
		mockFactor({ enabled: false, recoveryCodesRemaining: 0 });
		mockPost('', 400, errorBody('incorrect_password', 'password is incorrect'));
		await openDialog('two-factor-enable-btn');

		await user.type(screen.getByTestId(PASSWORD_FIELD), 'wrong{Enter}');

		await expect(
			screen.findByTestId('two-factor-password-message'),
		).resolves.toHaveTextContent('password is incorrect');
	});

	it.each(['totp_invalid_code', 'totp_too_many_attempts'])(
		'shows %s under the code',
		async (code) => {
			mockFactor({ enabled: true, recoveryCodesRemaining: 7 });
			mockPost('/disable', 400, errorBody(code, 'bad code'));
			await openDialog('two-factor-disable-btn');

			await verify('two-factor-disable-submit-btn');

			await expect(
				screen.findByTestId('two-factor-code-message'),
			).resolves.toHaveTextContent('bad code');
		},
	);

	it('shows any other error below the fields', async () => {
		mockFactor({ enabled: true, recoveryCodesRemaining: 7 });
		mockPost('/disable', 500, errorBody('internal', 'something broke'));
		await openDialog('two-factor-disable-btn');

		await verify('two-factor-disable-submit-btn');

		await expect(
			screen.findByTestId('two-factor-form-error'),
		).resolves.toHaveTextContent('something broke');
	});

	it('turns off with the password and a code', async () => {
		let request: unknown;
		mockFactor({ enabled: true, recoveryCodesRemaining: 7 });
		server.use(
			rest.post(`${FACTOR_URL}/disable`, async (req, res, ctx) => {
				request = await req.json();
				mockFactor({ enabled: false, recoveryCodesRemaining: 0 });
				return res(ctx.status(204));
			}),
		);
		await openDialog('two-factor-disable-btn');

		await verify('two-factor-disable-submit-btn');

		await expect(
			screen.findByTestId('two-factor-enable-btn'),
		).resolves.toBeInTheDocument();
		expect(request).toStrictEqual({ password: 'secret', code: '123456' });
		await waitFor(() =>
			expect(
				screen.queryByTestId('two-factor-disable-dialog'),
			).not.toBeInTheDocument(),
		);
	});

	it('makes new recovery codes with the password and a code', async () => {
		let request: unknown;
		mockFactor({ enabled: true, recoveryCodesRemaining: 1 });
		mockPost(
			'/recovery_codes',
			200,
			{ status: 'success', data: { recoveryCodes: RECOVERY_CODES } },
			(body) => {
				request = body;
			},
		);
		await openDialog('two-factor-regenerate-btn');

		await verify('two-factor-regenerate-submit-btn');

		await expect(
			screen.findByTestId('two-factor-recovery-codes'),
		).resolves.toHaveTextContent(RECOVERY_CODES.join(''));
		expect(request).toStrictEqual({ password: 'secret', code: '123456' });
	});
});

describe('ConfirmForm', () => {
	it('shows the QR code and the key as text, and copies the key', async () => {
		const user = userEvent.setup(NO_DELAY_USER_EVENT);
		render(
			<ConfirmForm
				id="confirm"
				setup={setup}
				isLoading={false}
				errors={{}}
				onSubmit={jest.fn()}
			/>,
		);

		expect(screen.getByTestId('two-factor-qr-code')).not.toBeEmptyDOMElement();
		expect(screen.getByTestId('two-factor-secret')).toHaveTextContent(
			setup.secret,
		);

		await user.click(screen.getByTestId('two-factor-copy-secret-btn'));
		expect(mockCopyToClipboard).toHaveBeenCalledWith(setup.secret);
	});
});

describe('RecoveryCodes', () => {
	it('copies and downloads one code per line', async () => {
		const user = userEvent.setup(NO_DELAY_USER_EVENT);
		render(<RecoveryCodes recoveryCodes={RECOVERY_CODES} />);

		await user.click(screen.getByTestId('two-factor-copy-codes-btn'));
		expect(mockCopyToClipboard).toHaveBeenCalledWith(RECOVERY_CODES.join('\n'));

		await user.click(screen.getByTestId('two-factor-download-codes-btn'));
		expect(downloadFile).toHaveBeenCalledWith(
			`${RECOVERY_CODES.join('\n')}\n`,
			'signoz-recovery-codes.txt',
			'text/plain',
		);
	});
});
