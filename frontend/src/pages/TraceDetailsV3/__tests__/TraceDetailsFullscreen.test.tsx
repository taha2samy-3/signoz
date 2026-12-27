import { act, fireEvent, render, screen } from 'tests/test-utils';

import { useTraceStore } from '../stores/traceStore';
import TraceDetailsWrapper from '../TraceDetailsWrapper/TraceDetailsWrapper';

jest.mock('../stores/TraceStoreSync', () => ({
	__esModule: true,
	default: ({ children }: { children: React.ReactNode }): JSX.Element => (
		<>{children}</>
	),
}));

describe('TraceDetailsWrapper fullscreen', () => {
	beforeEach(() => {
		useTraceStore.setState({ isFullscreen: false });
	});

	it('toggles fullscreen state and exits on Escape', () => {
		render(
			<TraceDetailsWrapper>
				<div>trace content</div>
			</TraceDetailsWrapper>,
		);

		const wrapper = screen.getByTestId('trace-details-wrapper');
		expect(wrapper).toHaveAttribute('data-fullscreen', 'false');

		act(() => {
			useTraceStore.getState().toggleFullscreen();
		});
		expect(wrapper).toHaveAttribute('data-fullscreen', 'true');

		fireEvent.keyDown(window, { key: 'Escape' });
		expect(wrapper).toHaveAttribute('data-fullscreen', 'false');
	});

	it('resets fullscreen on unmount', () => {
		const { unmount } = render(
			<TraceDetailsWrapper>
				<div>trace content</div>
			</TraceDetailsWrapper>,
		);

		act(() => {
			useTraceStore.getState().setIsFullscreen(true);
		});
		unmount();

		expect(useTraceStore.getState().isFullscreen).toBe(false);
	});
});
