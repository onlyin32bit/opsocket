import { getAllDocs } from '$lib/docs/content.server';
import { getSiteOrigin, project } from '$lib/site.server';
import type { RequestHandler } from './$types';

export const prerender = true;
export const trailingSlash = 'never';

const guideGroups = [
	{
		title: 'Getting started',
		slugs: ['getting-started/quick-start', 'getting-started/standalone-server', 'getting-started/attach-to-fiber']
	},
	{
		title: 'Common tasks',
		slugs: [
			'guides/browser-client',
			'guides/publish-events',
			'typescript/contract-generation',
			'guides/protect-an-endpoint',
			'guides/reconnect-and-resync'
		]
	},
	{
		title: 'Reference',
		slugs: ['api-reference/socket-and-attach', 'wire-protocol/envelopes-and-opcodes', 'wire-protocol/payloads-and-errors']
	}
];

export const GET: RequestHandler = () => {
	const origin = getSiteOrigin() ?? '';
	const docs = new Map(getAllDocs().map((doc) => [doc.slug, doc]));
	const groups = guideGroups.map(({ title, slugs }) => {
		const entries = slugs.map((slug) => {
			const doc = docs.get(slug);
			if (!doc) throw new Error(`Missing documentation for llms.txt: ${slug}`);
			return `- [${doc.title}](${origin}/docs/${doc.slug}.md): ${doc.description}`;
		});
		return `## ${title}\n\n${entries.join('\n')}`;
	});

	const text = [
		`# ${project.name}`,
		`> ${project.description}`,
		`Go module: \`${project.modulePath}\`. Requires Go 1.25 or newer. Licensed under Apache-2.0. It uses its own JSON wire protocol over standard WebSockets. The TypeScript generator emits types, not a browser client. Rooms and queued frames are process-local; missed events are not replayed.`,
		'These docs describe v0.3.0. Standalone startup (`New`, `Register`, `Listen`) and fluent event publishing were added in v0.2.0 and are not in v0.1.0. `TypeScriptSchema.EventTypes` was added in v0.3.0.',
		...groups,
		`## Source and releases\n\n- [Go package reference](${project.goReference}): Tagged versions and Go API.\n- [GitHub repository](${project.repository}): Source and runnable examples.\n- [Tags](${project.repository}/tags): Published module versions.`
	].join('\n\n');

	return new Response(`${text}\n`, {
		headers: { 'Content-Type': 'text/plain; charset=utf-8' }
	});
};
