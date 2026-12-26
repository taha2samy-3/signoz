export type TwoFactorDialog = 'setup' | 'regenerate' | 'disable';

export interface TwoFactorErrors {
	password?: string;
	code?: string;
	form?: string;
}

export interface TwoFactorVerification {
	password: string;
	code: string;
}

export interface TwoFactorDialogProps {
	open: boolean;
	onClose: () => void;
}
