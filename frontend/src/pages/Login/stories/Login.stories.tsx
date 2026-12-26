import type { Meta, StoryObj } from '@storybook/react-vite';

import { storyMocks } from '@/storybook/controls/defineStoryMocks';

import {
	refuseCode,
	refusePassword,
	showCodeStep,
	showOrganizations,
	showPasswordStep,
	showSingleSignOn,
} from './__story_mockdata__/login.play';
import Login from '../index';
import { loginMocks, type LoginArgs } from './Login.stories.mocks';

const pageStory = storyMocks(loginMocks, { layout: 'app' });

/**
 * The login page: the auth methods the org offers, the SSO redirect, and what a
 * failed callback leaves behind.
 *
 * Route: `/login`.
 */
const meta = {
	title: 'Pages/Auth/Login',
	tags: ['play'],
	component: Login,
	...pageStory,
	parameters: { ...pageStory.parameters },
} satisfies Meta<LoginArgs>;

export default meta;

type Story = StoryObj<LoginArgs>;

/** The first step: the email, which is what decides how the user signs in. */
export const Default: Story = {};

/** The email resolved to one password workspace, so the password field is next. */
export const PasswordStep: Story = {
	play: showPasswordStep,
};

/** An email in three workspaces: the organization has to be picked first. */
export const MultipleOrganizations: Story = {
	args: { orgs: 3 },
	play: showOrganizations,
};

/** A workspace behind an identity provider: no password, a hand-off instead. */
export const SingleSignOn: Story = {
	args: { authN: 'sso' },
	play: showSingleSignOn,
};

/** The password was refused. */
export const PasswordRefused: Story = {
	play: refusePassword,
};

/** The password was right, and the user has two-factor codes on. */
export const TwoFactorStep: Story = {
	args: { twoFactor: true },
	play: showCodeStep,
};

/** The two-factor code was wrong: the step stays, with the reason below it. */
export const TwoFactorRefused: Story = {
	args: { twoFactor: true },
	play: refuseCode,
};

/** Redirected back from the provider with the assertion rejected. */
export const CallbackFailed: Story = {
	args: { callbackError: true },
};
