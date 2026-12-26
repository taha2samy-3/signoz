/**
 * AI-owned. Generated and maintained by the `signoz-page-story` skill.
 * Do not hand-edit: regenerate instead.
 */

import setLocalStorageKey from 'api/browser/localstorage/set';
import type {
	ConfirmMyFactorTOTP200,
	CreateMyFactorTOTP201,
	GetMyFactorTOTP200,
} from 'api/generated/services/sigNoz.schemas';
import { LOCALSTORAGE } from 'constants/localStorage';

export const TIMEZONES = ['browser', 'overridden'] as const;

export type TimezoneChoice = (typeof TIMEZONES)[number];

/** Far enough from any CI machine's zone that the override banner always shows. */
const OVERRIDE_TIMEZONE = 'Asia/Tokyo';

/**
 * `TimezoneProvider` seeds itself from localStorage on mount and never asks the
 * backend, so the override is module state rather than a response.
 */
export const seedTimezone = (choice: TimezoneChoice): void => {
	setLocalStorageKey(
		LOCALSTORAGE.PREFERRED_TIMEZONE,
		choice === 'overridden' ? OVERRIDE_TIMEZONE : '',
	);
};

export const updatedUserResponse = (): Record<string, unknown> => ({
	status: 'success',
	data: { id: 'some-user-id' },
});

export const twoFactorResponse = (enabled: boolean): GetMyFactorTOTP200 => ({
	status: 'success',
	data: { enabled, recoveryCodesRemaining: enabled ? 8 : 0 },
});

export const twoFactorSetupResponse = (): CreateMyFactorTOTP201 => ({
	status: 'success',
	data: {
		secret: 'JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP',
		uri: 'otpauth://totp/SigNoz:anna@signoz.io?algorithm=SHA1&digits=6&issuer=SigNoz&period=30&secret=JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP',
	},
});

export const twoFactorRecoveryCodesResponse = (): ConfirmMyFactorTOTP200 => ({
	status: 'success',
	data: {
		recoveryCodes: Array.from(
			{ length: 10 },
			(_, index) => `EXAM-PLE${index % 8}-CODE-${'ABCDEFGHIJ'[index].repeat(4)}`,
		),
	},
});
