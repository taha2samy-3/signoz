import { CircleAlert } from '@signozhq/icons';
import { Callout } from '@signozhq/ui/callout';

interface FormErrorProps {
	message?: string;
}

function FormError({ message }: FormErrorProps): JSX.Element | null {
	if (!message) {
		return null;
	}

	return (
		<Callout
			color="danger"
			size="sm"
			icon={<CircleAlert />}
			testId="two-factor-form-error"
		>
			{message}
		</Callout>
	);
}

export default FormError;
