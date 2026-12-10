import { getAllDocSlugs, getDocMarkdown } from '$lib/docs/content.server';
import { getSiteOrigin } from '$lib/site.server';
import { error } from '@sveltejs/kit';
import type { EntryGenerator, RequestHandler } from './$types';

export const prerender = true;
export const trailingSlash = 'never';

export const entries: EntryGenerator = () =>
	getAllDocSlugs().map((slug) => {
		const [section, page] = slug.split('/');
		return { section, page };
	});

const slugs = new Set(getAllDocSlugs());

/** Point root-relative links at Markdown alternates so an agent stays in Markdown. */
function absolutizeLinks(markdown: string, origin: string): string {
	let inFence = false;
	return markdown
		.split('\n')
		.map((line) => {
			if (/^\s*(```|~~~)/.test(line)) inFence = !inFence;
			if (inFence) return line;
			return line.replace(/\]\((\/[^)\s#]*)(#[^)\s]*)?\)/g, (match, path: string, hash = '') => {
				const slug = path.match(/^\/docs\/(.+?)\/?$/)?.[1];
				if (slug && slugs.has(slug)) return `](${origin}/docs/${slug}.md)`;
				return `](${origin}${path}${hash})`;
			});
		})
		.join('\n');
}

export const GET: RequestHandler = ({ params }) => {
	const doc = getDocMarkdown(`${params.section}/${params.page}`);
	if (!doc) error(404, 'Documentation page not found');

	const origin = getSiteOrigin() ?? '';
	const description = doc.meta.description ? `\n\n> ${doc.meta.description}` : '';
	const body = `# ${doc.meta.title}${description}\n\n${absolutizeLinks(doc.body, origin)}\n`;

	return new Response(body, {
		headers: { 'Content-Type': 'text/markdown; charset=utf-8' }
	});
};
