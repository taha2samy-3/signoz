/**
 * AI-owned. Generated and maintained by the `signoz-page-story` skill.
 * Do not hand-edit: regenerate instead.
 */

import ROUTES from 'constants/routes';
import { rest } from 'msw';

import { choiceControl, toggleControl } from '@/storybook/controls/controls';
import { defineStoryMocks } from '@/storybook/controls/defineStoryMocks';
import type { PageStoryArgs } from '@/storybook/runtime/resolveStory';

import {
	MUTATION_OUTCOMES,
	type MutationOutcome,
	mutationResolver,
} from '../../stories/__story_mockdata__/mutationOutcome';

import {
	seedTimezone,
	TIMEZONES,
	type TimezoneChoice,
	twoFactorRecoveryCodesResponse,
	twoFactorResponse,
	twoFactorSetupResponse,
	updatedUserResponse,
} from './__story_mockdata__/account';

const PREFERENCES = 'Account · preferences';
const PROFILE = 'Account · profile';
const TWO_FACTOR = 'Account · two-factor';

const TWO_FACTOR_URL = 'http://localhost/api/v2/users/me/factor_totp';

export const accountMocks = defineStoryMocks({
	controls: {
		timezone: choiceControl<TimezoneChoice>('Timezone', {
			group: PREFERENCES,
			description:
				"Whether a timezone other than the browser's is stored. An override adds the amber marker and the button that clears it.",
			options: TIMEZONES,
			value: 'browser',
		}),
		nameUpdate: choiceControl<MutationOutcome>('Name update', {
			group: PROFILE,
			description:
				'How the PATCH behind "Update name" answers. `success` raises the "Name updated" toast, `loading` never answers, `error` opens the error modal.',
			options: MUTATION_OUTCOMES,
			value: 'success',
		}),
		passwordUpdate: choiceControl<MutationOutcome>('Password update', {
			group: PROFILE,
			description:
				'How the request behind "Reset password" answers. `success` raises the "Password updated" toast, `loading` never answers, `error` opens the error modal.',
			options: MUTATION_OUTCOMES,
			value: 'success',
		}),
		twoFactor: toggleControl('Two-factor on', {
			group: TWO_FACTOR,
			description:
				'Whether the user has two-factor codes on. On, the section counts the recovery codes and offers new ones and turning it off.',
			value: false,
		}),
		twoFactorUpdate: choiceControl<MutationOutcome>('Two-factor update', {
			group: TWO_FACTOR,
			description:
				'How every request of the two-factor dialogs answers. `success` moves to the next step, `loading` never answers, `error` shows the reason in the dialog.',
			options: MUTATION_OUTCOMES,
			value: 'success',
		}),
	},
	handlers: (values, response) => [
		rest.put(
			'http://localhost/api/v2/users/me',
			mutationResolver(values.nameUpdate, updatedUserResponse()),
		),

		rest.put(
			'http://localhost/api/v2/users/me/factor_password',
			mutationResolver(values.passwordUpdate, updatedUserResponse()),
		),

		rest.get(
			TWO_FACTOR_URL,
			response.json(() => twoFactorResponse(values.twoFactor)),
		),

		rest.post(
			TWO_FACTOR_URL,
			mutationResolver(values.twoFactorUpdate, twoFactorSetupResponse()),
		),

		rest.post(
			`${TWO_FACTOR_URL}/confirm`,
			mutationResolver(values.twoFactorUpdate, twoFactorRecoveryCodesResponse()),
		),

		rest.post(
			`${TWO_FACTOR_URL}/recovery_codes`,
			mutationResolver(values.twoFactorUpdate, twoFactorRecoveryCodesResponse()),
		),

		rest.post(
			`${TWO_FACTOR_URL}/disable`,
			mutationResolver(values.twoFactorUpdate),
		),
	],
	config: () => ({ route: ROUTES.MY_SETTINGS }),
	effect: ({ timezone }) => seedTimezone(timezone),
});

export type AccountArgs = PageStoryArgs<typeof accountMocks>;
