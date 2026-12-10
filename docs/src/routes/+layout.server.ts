import { getFirstDocSlug, getSearchIndex, getSidebarSections } from '$lib/docs/content.server';
import { getSiteOrigin } from '$lib/site.server';
import type { LayoutServerLoad } from './$types';

export const prerender = true;
export const trailingSlash = 'always';

export const load: LayoutServerLoad = async () => {
	const [sections, searchIndex] = await Promise.all([
		Promise.resolve(getSidebarSections()),
		getSearchIndex()
	]);

	return {
		sections,
		searchIndex,
		siteOrigin: getSiteOrigin(),
		firstDocSlug: getFirstDocSlug()
	};
};
