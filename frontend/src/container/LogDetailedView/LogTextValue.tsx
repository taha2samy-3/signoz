import { useMemo, useState } from 'react';
import { Button } from '@signozhq/ui/button';

import { getCollapsedText, getSanitizedLogBody } from './utils';

import styles from './LogTextValue.module.scss';

// Above this size the body is shown as it is: converting it blocks the page.
const MAX_BODY_SANITIZE_CHARS = 64 * 1024;

interface LogTextValueProps {
	text: string;
	isBody: boolean;
	testId: string;
}

function LogTextValue({
	text,
	isBody,
	testId,
}: LogTextValueProps): JSX.Element {
	const [isExpanded, setIsExpanded] = useState(false);
	const collapsedText = useMemo(() => getCollapsedText(text), [text]);
	const isCollapsible = collapsedText !== text;
	const shownText = isExpanded || !isCollapsible ? text : `${collapsedText}…`;

	const html = useMemo(
		() =>
			isBody && shownText.length <= MAX_BODY_SANITIZE_CHARS
				? {
						__html: getSanitizedLogBody(shownText, { shouldEscapeHtml: true }),
					}
				: undefined,
		[isBody, shownText],
	);

	return (
		<span className={styles.value} data-testid={testId}>
			{html ? (
				// Safe: getSanitizedLogBody runs the value through dompurify.
				// eslint-disable-next-line react/no-danger
				<span className={styles.text} dangerouslySetInnerHTML={html} />
			) : (
				<span className={styles.text}>{shownText}</span>
			)}
			{isCollapsible && (
				<span className={styles.toggle}>
					<Button
						variant="outlined"
						color="secondary"
						size="sm"
						aria-expanded={isExpanded}
						onClick={(): void => setIsExpanded((prev) => !prev)}
						testId={`${testId}-toggle`}
					>
						{isExpanded
							? 'Show less'
							: `Show all ${text.length.toLocaleString()} characters`}
					</Button>
				</span>
			)}
		</span>
	);
}

export default LogTextValue;
