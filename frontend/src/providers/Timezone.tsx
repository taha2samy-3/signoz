import React, {
	// eslint-disable-next-line no-restricted-imports
	createContext,
	Dispatch,
	SetStateAction,
	useCallback,
	// eslint-disable-next-line no-restricted-imports
	useContext,
	useMemo,
	useState,
} from 'react';
import getLocalStorageKey from 'api/browser/localstorage/get';
import setLocalStorageKey from 'api/browser/localstorage/set';
import {
	getBrowserTimezone,
	getTimezoneObjectByTimezoneString,
	Timezone,
	UTC_TIMEZONE,
} from 'components/CustomTimePicker/timezoneUtils';
import { LOCALSTORAGE } from 'constants/localStorage';
import useTimezoneFormatter, {
	FormatTimezoneAdjustedTimestamp,
	TimestampInput,
} from 'hooks/useTimezoneFormatter/useTimezoneFormatter';

export interface TimezoneContextType {
	timezone: Timezone;
	browserTimezone: Timezone;
	updateTimezone: (timezone: Timezone) => void;
	formatTimezoneAdjustedTimestamp: FormatTimezoneAdjustedTimestamp;
	formatTimezoneAdjustedTimestampOptional: (
		input: TimestampInput | undefined,
		format?: string,
	) => string;
	isAdaptationEnabled: boolean;
	setIsAdaptationEnabled: Dispatch<SetStateAction<boolean>>;
}

const TimezoneContext = createContext<TimezoneContextType | undefined>(
	undefined,
);

declare global {
	interface Window {
		__SIGNOZ_DEFAULT_TIMEZONE__?: string;
	}
}

export function resolveInitialTimezone({
	storedValue,
	search,
	defaultTimezone,
	browserTimezone,
}: {
	storedValue: string | null;
	search: string;
	defaultTimezone?: string;
	browserTimezone: Timezone;
}): Timezone {
	const queryTimezone = new URLSearchParams(search).get('tz');
	for (const candidate of [queryTimezone, storedValue, defaultTimezone]) {
		if (!candidate) {
			continue;
		}
		if (candidate.toUpperCase() === 'UTC') {
			return UTC_TIMEZONE;
		}
		try {
			return getTimezoneObjectByTimezoneString(candidate);
		} catch {
			// Ignore invalid timezone values and try the next fallback.
		}
	}
	return browserTimezone;
}

function TimezoneProvider({
	children,
}: {
	children: React.ReactNode;
}): JSX.Element {
	const getStoredTimezoneValue = (): string | null => {
		try {
			return getLocalStorageKey(LOCALSTORAGE.PREFERRED_TIMEZONE);
		} catch (error) {
			console.error('Error reading timezone from localStorage:', error);
		}
		return null;
	};

	const setStoredTimezoneValue = (value: string): void => {
		try {
			setLocalStorageKey(LOCALSTORAGE.PREFERRED_TIMEZONE, value);
		} catch (error) {
			console.error('Error saving timezone to localStorage:', error);
		}
	};

	const browserTimezone = useMemo(() => getBrowserTimezone(), []);

	const [timezone, setTimezone] = useState<Timezone>(() =>
		resolveInitialTimezone({
			storedValue: getStoredTimezoneValue(),
			search: typeof window !== 'undefined' ? window.location.search : '',
			defaultTimezone:
				typeof window !== 'undefined'
					? window.__SIGNOZ_DEFAULT_TIMEZONE__
					: undefined,
			browserTimezone,
		}),
	);

	const [isAdaptationEnabled, setIsAdaptationEnabled] = useState(true);

	const updateTimezone = useCallback((timezone: Timezone): void => {
		if (!timezone.value) {
			return;
		}

		// TODO(shaheer): replace this with user preferences API
		setStoredTimezoneValue(timezone.value);
		setTimezone(timezone);
		// Enable adaptation when a new timezone is set
		setIsAdaptationEnabled(true);
	}, []);

	const { formatTimezoneAdjustedTimestamp } = useTimezoneFormatter({
		userTimezone: timezone,
	});

	const formatTimezoneAdjustedTimestampOptional = useCallback(
		(date: TimestampInput | undefined, format?: string): string => {
			if (!date) {
				return '—';
			}
			const d = new Date(date);

			if (Number.isNaN(d.getTime())) {
				return '—';
			}

			return formatTimezoneAdjustedTimestamp(date, format);
		},
		[formatTimezoneAdjustedTimestamp],
	);

	const value = React.useMemo(
		() => ({
			timezone: isAdaptationEnabled ? timezone : UTC_TIMEZONE,
			browserTimezone,
			updateTimezone,
			formatTimezoneAdjustedTimestamp,
			formatTimezoneAdjustedTimestampOptional,
			isAdaptationEnabled,
			setIsAdaptationEnabled,
		}),
		[
			timezone,
			browserTimezone,
			updateTimezone,
			formatTimezoneAdjustedTimestamp,
			formatTimezoneAdjustedTimestampOptional,
			isAdaptationEnabled,
		],
	);

	return (
		<TimezoneContext.Provider value={value}>{children}</TimezoneContext.Provider>
	);
}

export const useTimezone = (): TimezoneContextType => {
	const context = useContext(TimezoneContext);
	if (context === undefined) {
		throw new Error('useTimezone must be used within a TimezoneProvider');
	}
	return context;
};

export default TimezoneProvider;
