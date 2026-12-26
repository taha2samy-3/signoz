export interface Props {
	email: string;
	password: string;
	orgId: string;
	code?: string;
}

export interface Token {
	accessToken: string;
	refreshToken: string;
}
