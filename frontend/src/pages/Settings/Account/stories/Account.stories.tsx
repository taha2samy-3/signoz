import type { Meta, StoryObj } from '@storybook/react-vite';

import { storyMocks } from '@/storybook/controls/defineStoryMocks';

import {
	fillDifferentPasswords,
	refuseNewRecoveryCodes,
	revealCurrentPassword,
	reuseCurrentPassword,
	saveName,
	savePassword,
	setUpTwoFactor,
	showResetPassword,
	showTurnOffTwoFactor,
	showUpdateName,
	turnOnTwoFactor,
} from './__story_mockdata__/account.play';
import { accountMocks, type AccountArgs } from './Account.stories.mocks';

import SettingsPage from '../../Settings';

const pageStory = storyMocks(accountMocks, { layout: 'app' });

/**
 * The signed in user's own settings: name, password, two-factor codes and timezone.
 *
 * Route: `/settings/my-settings`.
 */
const meta = {
	title: 'Pages/Settings/Account',
	tags: ['play'],
	component: SettingsPage,
	...pageStory,
	parameters: { ...pageStory.parameters },
} satisfies Meta<AccountArgs>;

export default meta;

type Story = StoryObj<AccountArgs>;

/**
 * The signed-in user's own settings: who they are signed in as, the theme and
 * console preferences that follow them, and the license key of the instance.
 */
export const Default: Story = {};

/**
 * A user reading timestamps in a zone other than their browser's, which the
 * console flags so a misread graph is traceable to the setting.
 */
export const TimezoneOverridden: Story = {
	args: { timezone: 'overridden' },
};

/** The name the rest of the console shows this user under. */
export const UpdateName: Story = {
	play: showUpdateName,
};

/** A new name on its way: the button spins and the field locks until it lands. */
export const UpdateNameSaving: Story = {
	args: { nameUpdate: 'loading' },
	play: saveName,
};

/** Changing the password from inside the console rather than the reset flow. */
export const ResetPassword: Story = {
	play: showResetPassword,
};

/** Both passwords filled in and different, so the reset is ready to send. */
export const ResetPasswordReady: Story = {
	play: fillDifferentPasswords,
};

/** The new password repeats the current one: flagged, and the reset stays off. */
export const PasswordUnchanged: Story = {
	play: reuseCurrentPassword,
};

/** The current password shown in plain text through the field's eye toggle. */
export const PasswordRevealed: Story = {
	play: revealCurrentPassword,
};

/** A new password on its way: the button spins and the fields lock until it lands. */
export const ResetPasswordSaving: Story = {
	args: { passwordUpdate: 'loading' },
	play: savePassword,
};

/**
 * A new name saved: the toast confirming it. Set Name update to `error` or
 * `loading` to see the modal instead.
 */
export const NameUpdatedToast: Story = {
	play: saveName,
};

/**
 * A new password saved: the toast confirming it. Set Password update to `error`
 * or `loading` to see the modal instead.
 */
export const PasswordUpdatedToast: Story = {
	play: savePassword,
};

/** Two-factor codes are on: the recovery codes left, new ones, and turning it off. */
export const TwoFactorOn: Story = {
	args: { twoFactor: true },
};

/** The password was right: the QR code and the key for the authenticator app. */
export const TwoFactorSetup: Story = {
	play: setUpTwoFactor,
};

/** The code was right: the recovery codes, which are shown this one time. */
export const TwoFactorRecoveryCodes: Story = {
	play: turnOnTwoFactor,
};

/** Turning it off takes the password and a code. */
export const TwoFactorTurnOff: Story = {
	args: { twoFactor: true },
	play: showTurnOffTwoFactor,
};

/** New recovery codes refused: the reason shows in the dialog. */
export const TwoFactorRefused: Story = {
	args: { twoFactor: true, twoFactorUpdate: 'error' },
	play: refuseNewRecoveryCodes,
};
