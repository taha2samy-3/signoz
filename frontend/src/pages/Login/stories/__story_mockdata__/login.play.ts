import { expect, userEvent, waitFor, within } from 'storybook/test';

import type { LoginArgs } from '../Login.stories.mocks';
import { LOGIN_EMAIL } from './login';

interface PlayContext {
	canvasElement: HTMLElement;
	args: LoginArgs;
}

/** More than one organization has to be picked before the page knows the sign-in method. */
const asksForPassword = (args: LoginArgs): boolean =>
	args.orgs === 1 && args.authN === 'password';

/** The page resolves the workspace before it asks for anything else. */
const submitEmail = async (canvasElement: HTMLElement): Promise<void> => {
	const canvas = within(canvasElement);

	// Both the field and the button are disabled until the version call the page
	// gates on has come back, which outlasts the story's first paint.
	const email = await canvas.findByTestId('email');
	await waitFor(() => expect(email).toBeEnabled());
	await userEvent.type(email, LOGIN_EMAIL);

	const next = canvas.getByRole('button', { name: /next/i });
	await waitFor(() => expect(next).not.toHaveAttribute('aria-disabled', 'true'));
	await userEvent.click(next);
};

const submitPassword = async (canvasElement: HTMLElement): Promise<void> => {
	await submitEmail(canvasElement);
	await userEvent.type(
		await within(canvasElement).findByTestId('password'),
		'password{Enter}',
	);
};

export const showPasswordStep = async ({
	canvasElement,
	args,
}: PlayContext): Promise<void> => {
	await submitEmail(canvasElement);
	if (!asksForPassword(args)) {
		return;
	}
	await expect(
		await within(canvasElement).findByTestId('password'),
	).toBeVisible();
};

export const showOrganizations = async ({
	canvasElement,
	args,
}: PlayContext): Promise<void> => {
	await submitEmail(canvasElement);
	if (args.orgs < 2) {
		return;
	}
	await expect(await within(canvasElement).findByTestId('orgId')).toBeVisible();
};

export const showSingleSignOn = async ({
	canvasElement,
	args,
}: PlayContext): Promise<void> => {
	await submitEmail(canvasElement);
	if (args.orgs !== 1 || args.authN !== 'sso') {
		return;
	}
	// The hand-off only renders once the session context has answered.
	await within(canvasElement).findByRole('button', {
		name: /sign in with sso/i,
	});
};

export const refusePassword = async ({
	canvasElement,
	args,
}: PlayContext): Promise<void> => {
	if (!asksForPassword(args)) {
		return;
	}
	await submitPassword(canvasElement);
	if (args.twoFactor) {
		return;
	}
	await within(canvasElement).findByText(/invalid email or password/i);
};

export const showCodeStep = async ({
	canvasElement,
	args,
}: PlayContext): Promise<void> => {
	if (!asksForPassword(args)) {
		return;
	}
	await submitPassword(canvasElement);
	if (!args.twoFactor) {
		return;
	}
	await expect(
		await within(canvasElement).findByTestId('totp-code'),
	).toBeVisible();
};

export const refuseCode = async (context: PlayContext): Promise<void> => {
	await showCodeStep(context);
	if (!asksForPassword(context.args) || !context.args.twoFactor) {
		return;
	}
	const canvas = within(context.canvasElement);
	await userEvent.type(canvas.getByTestId('totp-code'), '123456{Enter}');
	await canvas.findByText(/wrong or was already used/i);
};
