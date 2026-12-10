import { getAllDocSlugs } from '$lib/docs/content.server';
import { getSiteOrigin } from '$lib/site.server';
import type { RequestHandler } from './$types';

export const prerender = true;
export const trailingSlash = 'never';

const LEGAL_PATHS = [
	'/legal/',
	'/legal/license/',
	'/legal/privacy/',
	'/legal/terms/',
	'/legal/security/',
	'/legal/notices/'
];

export const GET: RequestHandler = () => {
	const origin = getSiteOrigin();

	const paths = [
		'/',
		...getAllDocSlugs().map((slug) => `/docs/${slug}/`),
		...LEGAL_PATHS
	];

	const urls = origin
		? paths.map((pathname) => `\t<url>\n\t\t<loc>${origin}${pathname}</loc>\n\t</url>`).join('\n')
		: '';

	const xml = `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`;

	return new Response(xml, {
		headers: {
			'Content-Type': 'application/xml; charset=utf-8'
		}
	});
};
