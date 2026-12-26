import { Typography } from '@signozhq/ui/typography';
import CopyButton from 'periscope/components/CopyButton/CopyButton';
import { getAbsoluteUrl } from 'utils/basePath';

import styles from './ServiceProviderDetails.module.scss';

interface ServiceProviderDetailsProps {
	signingCertificate?: string | null;
}

function ServiceProviderDetails({
	signingCertificate,
}: ServiceProviderDetailsProps): JSX.Element {
	const details = [
		{
			label: 'Entity ID (audience)',
			value: window.location.host,
			testId: 'saml-sp-entity-id',
		},
		{
			label: 'ACS URL (reply URL)',
			value: getAbsoluteUrl('/api/v1/complete/saml'),
			testId: 'saml-sp-acs-url',
		},
		...(signingCertificate
			? [
					{
						label: 'Request signing certificate',
						value: signingCertificate,
						testId: 'saml-sp-signing-certificate',
					},
				]
			: []),
	];

	return (
		<section
			className={styles.container}
			data-testid="saml-service-provider-details"
		>
			<Typography
				variant="paragraph"
				size="base"
				weight="bold"
				color="main"
				as="span"
				textOverflow="wrap"
			>
				Copy these values into your identity provider
			</Typography>
			{details.map(({ label, value, testId }) => (
				<div key={testId} className={styles.row}>
					<Typography
						variant="paragraph"
						size="base"
						weight="regular"
						color="secondary"
						as="span"
						textOverflow="wrap"
					>
						{label}
					</Typography>
					<Typography
						variant="code"
						size="base"
						weight="regular"
						color="main"
						as="span"
						display="block"
						textOverflow="ellipsis"
						data-testid={testId}
					>
						{value}
					</Typography>
					<CopyButton
						value={value}
						ariaLabel={`Copy ${label}`}
						testId={`${testId}-copy`}
					/>
				</div>
			))}
			{!signingCertificate && (
				<Typography
					variant="paragraph"
					size="base"
					weight="regular"
					color="secondary"
					as="span"
					textOverflow="wrap"
					data-testid="saml-sp-signing-certificate-hint"
				>
					The request signing certificate appears here once the domain is saved.
				</Typography>
			)}
			<Typography
				variant="paragraph"
				size="base"
				weight="regular"
				color="secondary"
				as="span"
				textOverflow="wrap"
			>
				SAML works only from the address set in SIGNOZ_GLOBAL_EXTERNAL__URL. Open
				SigNoz at that address before you copy these values.
			</Typography>
		</section>
	);
}

ServiceProviderDetails.defaultProps = {
	signingCertificate: undefined,
};

export default ServiceProviderDetails;
