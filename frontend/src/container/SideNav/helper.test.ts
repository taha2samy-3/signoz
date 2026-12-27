import { getNavItemHref, getQueryString } from './helper';

describe('getQueryString', () => {
	it('returns an array of query strings for given available parameters and URLSearchParams', () => {
		const availableParams = ['param1', 'param2', 'param3'];
		const params = new URLSearchParams(
			'param1=value1&param2=value2&param4=value4',
		);

		const result = getQueryString(availableParams, params);

		expect(result).toStrictEqual(['param1=value1', 'param2=value2', '']);
	});

	it('returns an array of empty strings if no matching parameters are found', () => {
		const availableParams = ['param1', 'param2', 'param3'];
		const params = new URLSearchParams('param4=value4&param5=value5');

		const result = getQueryString(availableParams, params);

		expect(result).toStrictEqual(['', '', '']);
	});

	it('returns an empty array if the available parameters list is empty', () => {
		const availableParams: string[] = [];
		const params = new URLSearchParams(
			'param1=value1&param2=value2&param3=value3',
		);

		const result = getQueryString(availableParams, params);

		expect(result).toStrictEqual([]);
	});
});

describe('getNavItemHref', () => {
	it('returns route paths for regular nav keys', () => {
		expect(getNavItemHref('/logs/logs-explorer')).toBe('/logs/logs-explorer');
		expect(getNavItemHref('/alerts?tab=Channels')).toBe('/alerts?tab=Channels');
	});

	it('returns undefined for non-route actions', () => {
		expect(getNavItemHref('quick-search')).toBeUndefined();
		expect(getNavItemHref('chat-support')).toBeUndefined();
		expect(getNavItemHref(undefined)).toBeUndefined();
	});

	it('resolves the settings route override', () => {
		expect(
			getNavItemHref('/settings', {
				settingsKey: '/settings',
				settingsRoute: '/settings/org-settings',
			}),
		).toBe('/settings/org-settings');
	});

	it('resumes the active AI assistant conversation when present', () => {
		expect(
			getNavItemHref('/ai-assistant/new', {
				aiAssistantKey: '/ai-assistant/new',
				aiAssistantRouteTemplate: '/ai-assistant/:conversationId',
				aiAssistantConversationId: 'conv-42',
			}),
		).toBe('/ai-assistant/conv-42');

		expect(
			getNavItemHref('/ai-assistant/new', {
				aiAssistantKey: '/ai-assistant/new',
				aiAssistantRouteTemplate: '/ai-assistant/:conversationId',
				aiAssistantConversationId: null,
			}),
		).toBe('/ai-assistant/new');
	});
});
