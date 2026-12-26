import { FormEvent, useCallback, useState } from 'react';
import { InputField } from '@signozhq/ui/input';

import FormError from './FormError';
import { TwoFactorErrors, TwoFactorVerification } from './types';

import styles from './TwoFactorAuthentication.module.scss';

interface VerificationFormProps {
	id: string;
	isLoading: boolean;
	errors: TwoFactorErrors;
	onSubmit: (verification: TwoFactorVerification) => void;
}

function VerificationForm({
	id,
	isLoading,
	errors,
	onSubmit,
}: VerificationFormProps): JSX.Element {
	const [password, setPassword] = useState('');
	const [code, setCode] = useState('');

	const handleSubmit = useCallback(
		(event: FormEvent): void => {
			event.preventDefault();
			if (!isLoading) {
				onSubmit({ password, code });
			}
		},
		[code, isLoading, onSubmit, password],
	);

	return (
		<form id={id} className={styles.stack} onSubmit={handleSubmit}>
			<InputField.Password
				label="Current password"
				testId="two-factor-password"
				autoComplete="current-password"
				required
				value={password}
				onChange={(event): void => setPassword(event.target.value)}
				error={errors.password}
			/>
			<InputField
				label="Two-factor code"
				description="From your authenticator app, or a recovery code."
				testId="two-factor-code"
				autoComplete="one-time-code"
				required
				value={code}
				onChange={(event): void => setCode(event.target.value)}
				error={errors.code}
			/>
			<FormError message={errors.form} />
		</form>
	);
}

export default VerificationForm;
