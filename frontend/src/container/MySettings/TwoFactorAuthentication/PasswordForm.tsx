import { FormEvent, useCallback, useState } from 'react';
import { InputField } from '@signozhq/ui/input';

import FormError from './FormError';
import { TwoFactorErrors } from './types';

import styles from './TwoFactorAuthentication.module.scss';

interface PasswordFormProps {
	id: string;
	isLoading: boolean;
	errors: TwoFactorErrors;
	onSubmit: (password: string) => void;
}

function PasswordForm({
	id,
	isLoading,
	errors,
	onSubmit,
}: PasswordFormProps): JSX.Element {
	const [password, setPassword] = useState('');

	const handleSubmit = useCallback(
		(event: FormEvent): void => {
			event.preventDefault();
			if (!isLoading) {
				onSubmit(password);
			}
		},
		[isLoading, onSubmit, password],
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
			<FormError message={errors.form} />
		</form>
	);
}

export default PasswordForm;
