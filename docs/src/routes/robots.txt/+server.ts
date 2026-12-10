import { getSiteOrigin } from '$lib/site.server';
import type { RequestHandler } from './$types';

export const prerender = true;
export const trailingSlash = 'never';

export const GET: RequestHandler = () => {
	const origin = getSiteOrigin();
	const sitemap = origin ? `\nSitemap: ${origin}/sitemap.xml\n` : '';

	return new Response(`User-agent: *\nAllow: /\n${sitemap}`, {
		headers: { 'Content-Type': 'text/plain; charset=utf-8' }
	});
};
