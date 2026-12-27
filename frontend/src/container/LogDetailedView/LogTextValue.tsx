import { useEffect, useMemo, useRef, useState } from 'react';
import { useCopyToClipboard } from 'react-use';
import { Button } from '@signozhq/ui/button';

import { getCollapsedText, getSanitizedLogBody } from './utils';

import styles from './LogTextValue.module.scss';

// Above this size the body is shown as it is: converting it blocks the page.
const MAX_BODY_SANITIZE_CHARS = 64 * 1024;
const COPIED_RESET_MS = 2000;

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
	const [isCopied, setIsCopied] = useState(false);
	const [, copyToClipboard] = useCopyToClipboard();
	const resetTimerRef = useRef<number>();
	const collapsedText = useMemo(() => getCollapsedText(text), [text]);
	const isCollapsible = collapsedText !== text;
	const shownText = isExpanded || !isCollapsible ? text : `${collapsedText}…`;

	useEffect(
		() => (): void => {
			window.clearTimeout(resetTimerRef.current);
		},
		[],
	);

	const handleCopy = (): void => {
		copyToClipboard(text);
		setIsCopied(true);
		window.clearTimeout(resetTimerRef.current);
		resetTimerRef.current = window.setTimeout(
			() => setIsCopied(false),
			COPIED_RESET_MS,
		);
	};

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
					<Button
						variant="outlined"
						color="secondary"
						size="sm"
						onClick={handleCopy}
						testId={`${testId}-copy`}
					>
						{isCopied ? 'Copied' : 'Copy full value'}
					</Button>
				</span>
			)}
		</span>
	);
}

export default LogTextValue;
