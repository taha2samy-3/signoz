import { convertToApiError } from 'api/ErrorResponseHandlerForGeneratedAPIs';
import { RenderErrorResponseDTO } from 'api/generated/services/sigNoz.schemas';
import { ErrorType } from 'api/generatedAPIInstance';

import { PASSWORD_ERROR_CODES, TOTP_CODE_ERROR_CODES } from './constants';
import { TwoFactorErrors } from './types';

export function getTwoFactorErrors(
	error: ErrorType<RenderErrorResponseDTO> | null,
): TwoFactorErrors {
	const apiError = convertToApiError(error);
	if (!apiError) {
		return {};
	}

	const message = apiError.getErrorMessage();
	if (PASSWORD_ERROR_CODES.includes(apiError.getErrorCode())) {
		return { password: message };
	}
	if (TOTP_CODE_ERROR_CODES.includes(apiError.getErrorCode())) {
		return { code: message };
	}
	return { form: message };
}
