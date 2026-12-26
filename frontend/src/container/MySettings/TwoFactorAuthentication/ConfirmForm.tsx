import { FormEvent, useCallback, useState } from 'react';
import { Copy } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { InputField } from '@signozhq/ui/input';
import { Typography } from '@signozhq/ui/typography';
import { QRCode } from 'antd';
import { TypesGettableFactorTOTPSetupDTO } from 'api/generated/services/sigNoz.schemas';

import FormError from './FormError';
import { TwoFactorErrors } from './types';
import { useCopyWithToast } from './useCopyWithToast';

import styles from './TwoFactorAuthentication.module.scss';

interface ConfirmFormProps {
	id: string;
	setup: TypesGettableFactorTOTPSetupDTO;
	isLoading: boolean;
	errors: TwoFactorErrors;
	onSubmit: (code: string) => void;
}

function ConfirmForm({
	id,
	setup,
	isLoading,
	errors,
	onSubmit,
}: ConfirmFormProps): JSX.Element {
	const [code, setCode] = useState('');
	const handleCopy = useCopyWithToast(setup.secret, 'Key copied to clipboard');

	const handleSubmit = useCallback(
		(event: FormEvent): void => {
			event.preventDefault();
			if (!isLoading) {
				onSubmit(code);
			}
		},
		[code, isLoading, onSubmit],
	);

	return (
		<form id={id} className={styles.stack} onSubmit={handleSubmit}>
			<figure
				className={styles.qrCode}
				aria-label="QR code for your authenticator app"
				data-testid="two-factor-qr-code"
			>
				<QRCode
					value={setup.uri}
					type="svg"
					size={200}
					color="#000"
					bgColor="#fff"
				/>
			</figure>
			<div className={styles.secretRow}>
				<Typography
					variant="paragraph"
					size="base"
					weight="regular"
					color="secondary"
					as="span"
					textOverflow="wrap"
				>
					If you cannot scan it, enter this key in the app:
				</Typography>
				<div className={styles.secret}>
					<Typography
						variant="code"
						size="base"
						weight="regular"
						color="main"
						as="code"
						textOverflow="wrap"
						testId="two-factor-secret"
					>
						{setup.secret}
					</Typography>
				</div>
				<Button
					variant="outlined"
					color="secondary"
					size="sm"
					type="button"
					prefix={<Copy size={14} />}
					onClick={handleCopy}
					testId="two-factor-copy-secret-btn"
				>
					Copy key
				</Button>
			</div>
			<InputField
				label="Code from the app"
				testId="two-factor-code"
				inputMode="numeric"
				autoComplete="one-time-code"
				placeholder="123456"
				required
				value={code}
				onChange={(event): void => setCode(event.target.value)}
				error={errors.code}
			/>
			<FormError message={errors.form} />
		</form>
	);
}

export default ConfirmForm;
