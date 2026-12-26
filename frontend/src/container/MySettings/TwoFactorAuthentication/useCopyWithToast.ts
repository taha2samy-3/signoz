import { useCallback, useEffect } from 'react';
import { useCopyToClipboard } from 'react-use';
import { toast } from '@signozhq/ui/toast';

export function useCopyWithToast(
	text: string,
	successMessage: string,
): () => void {
	const [copyState, copyToClipboard] = useCopyToClipboard();

	useEffect(() => {
		if (copyState?.error) {
			toast.danger('Failed to copy to clipboard', {
				action: { label: 'Dismiss' },
			});
		} else if (copyState?.value) {
			toast.success(successMessage);
		}
	}, [copyState, successMessage]);

	return useCallback((): void => copyToClipboard(text), [copyToClipboard, text]);
}
