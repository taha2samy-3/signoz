import { fireEvent, render, screen } from 'tests/test-utils';

import NavItem from '../NavItem';
import type { SidebarItem } from '../sideNav.types';

const item: SidebarItem = {
	key: '/logs/logs-explorer',
	label: 'Logs',
	icon: <span>icon</span>,
	itemKey: 'logs',
};

describe('NavItem', () => {
	it('renders an anchor link when href is provided and calls onClick on plain click', () => {
		const onClick = jest.fn();

		render(
			<NavItem
				item={item}
				href="/logs/logs-explorer"
				isActive={false}
				isDisabled={false}
				onClick={onClick}
				dataTestId="nav-item-logs"
			/>,
		);

		const link = screen.getByRole('link', { name: /Logs/i });
		expect(link).toHaveAttribute('href', '/logs/logs-explorer');

		fireEvent.click(link);
		expect(onClick).toHaveBeenCalledTimes(1);
	});

	it('lets the browser handle modified clicks on anchor links', () => {
		const onClick = jest.fn();

		render(
			<NavItem
				item={item}
				href="/logs/logs-explorer"
				isActive={false}
				isDisabled={false}
				onClick={onClick}
			/>,
		);

		const link = screen.getByRole('link', { name: /Logs/i });
		const event = new MouseEvent('click', {
			bubbles: true,
			cancelable: true,
			ctrlKey: true,
		});
		link.dispatchEvent(event);

		expect(onClick).not.toHaveBeenCalled();
		expect(event.defaultPrevented).toBe(false);
	});

	it('lets the browser handle middle clicks on anchor links', () => {
		const onClick = jest.fn();

		render(
			<NavItem
				item={item}
				href="/logs/logs-explorer"
				isActive={false}
				isDisabled={false}
				onClick={onClick}
			/>,
		);

		const link = screen.getByRole('link', { name: /Logs/i });
		const event = new MouseEvent('click', {
			bubbles: true,
			cancelable: true,
			button: 1,
		});
		link.dispatchEvent(event);

		expect(onClick).not.toHaveBeenCalled();
		expect(event.defaultPrevented).toBe(false);
	});

	it('renders a non-link button-like item when href is omitted', () => {
		const onClick = jest.fn();

		render(
			<NavItem
				item={{ ...item, key: 'quick-search', label: 'Search' }}
				isActive={false}
				isDisabled={false}
				onClick={onClick}
				dataTestId="nav-item-search"
			/>,
		);

		expect(screen.queryByRole('link')).not.toBeInTheDocument();
		fireEvent.click(screen.getByTestId('nav-item-search'));
		expect(onClick).toHaveBeenCalledTimes(1);
	});

	it('does not navigate when toggling pin inside a link', () => {
		const onClick = jest.fn();
		const onTogglePin = jest.fn();

		render(
			<NavItem
				item={item}
				href="/logs/logs-explorer"
				isActive={false}
				isDisabled={false}
				onClick={onClick}
				onTogglePin={onTogglePin}
			/>,
		);

		fireEvent.click(screen.getByTestId('nav-item-pin-logs'));

		expect(onTogglePin).toHaveBeenCalledWith(item);
		expect(onClick).not.toHaveBeenCalled();
	});

	it('does not render a link when disabled', () => {
		const onClick = jest.fn();

		render(
			<NavItem
				item={item}
				href="/logs/logs-explorer"
				isActive={false}
				isDisabled
				onClick={onClick}
				dataTestId="nav-item-logs"
			/>,
		);

		expect(screen.queryByRole('link')).not.toBeInTheDocument();
		const disabled = screen.getByTestId('nav-item-logs');
		expect(disabled).toHaveAttribute('aria-disabled', 'true');
		fireEvent.click(disabled);
		expect(onClick).not.toHaveBeenCalled();
	});
});
