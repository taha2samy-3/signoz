import {
	UTC_TIMEZONE,
	type Timezone,
} from 'components/CustomTimePicker/timezoneUtils';

import { resolveInitialTimezone } from '../Timezone';

const cairo: Timezone = {
	name: 'Cairo',
	value: 'Africa/Cairo',
	offset: 'UTC+2',
	searchIndex: 'Africa/Cairo',
};

describe('resolveInitialTimezone', () => {
	it('prefers the tz query parameter over stored and default values', () => {
		expect(
			resolveInitialTimezone({
				storedValue: 'Africa/Cairo',
				search: '?tz=UTC',
				defaultTimezone: 'America/New_York',
				browserTimezone: cairo,
			}),
		).toBe(UTC_TIMEZONE);
	});

	it('falls back to stored preference, then default timezone, then browser', () => {
		expect(
			resolveInitialTimezone({
				storedValue: 'UTC',
				search: '',
				defaultTimezone: 'America/New_York',
				browserTimezone: cairo,
			}),
		).toBe(UTC_TIMEZONE);

		expect(
			resolveInitialTimezone({
				storedValue: null,
				search: '',
				defaultTimezone: 'utc',
				browserTimezone: cairo,
			}),
		).toBe(UTC_TIMEZONE);

		expect(
			resolveInitialTimezone({
				storedValue: null,
				search: '',
				defaultTimezone: undefined,
				browserTimezone: cairo,
			}),
		).toBe(cairo);
	});

	it('ignores an invalid tz query parameter and falls back to stored value', () => {
		expect(
			resolveInitialTimezone({
				storedValue: 'UTC',
				search: '?tz=Invalid/Zone',
				defaultTimezone: undefined,
				browserTimezone: cairo,
			}),
		).toBe(UTC_TIMEZONE);
	});
});
