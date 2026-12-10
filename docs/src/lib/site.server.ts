export const project = {
	name: 'opsocket',
	modulePath: 'github.com/onlyin32bit/opsocket',
	repository: 'https://github.com/onlyin32bit/opsocket',
	goReference: 'https://pkg.go.dev/github.com/onlyin32bit/opsocket',
	description:
		'Typed WebSocket RPC and live events for Go. Run a standalone server or attach to Fiber v2, and generate TypeScript types for your client.'
} as const;

export function getSiteOrigin(): string | null {
	const value = process.env.SITE_URL?.trim();
	if (!value) return null;

	const { protocol, origin } = new URL(value);
	if (protocol !== 'https:' && protocol !== 'http:') {
		throw new Error('SITE_URL must be an HTTP or HTTPS URL.');
	}

	return origin;
}

export function getSoftwareMetadata(): string {
	const json = JSON.stringify({
		'@context': 'https://schema.org',
		'@type': 'SoftwareSourceCode',
		name: project.name,
		identifier: project.modulePath,
		description: project.description,
		url: getSiteOrigin() ?? project.repository,
		codeRepository: project.repository,
		programmingLanguage: 'Go',
		runtimePlatform: 'Go 1.25 or newer',
		license: `${project.repository}/blob/main/LICENSE`,
		sameAs: project.goReference
	});

	return `<script type="application/ld+json">${json.replaceAll('<', '\\u003c')}</script>`;
}
