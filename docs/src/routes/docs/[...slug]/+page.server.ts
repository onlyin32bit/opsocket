import { getAllDocSlugs, getDocBySlug } from '$lib/docs/content.server';
import { error } from '@sveltejs/kit';
import type { EntryGenerator, PageServerLoad } from './$types';

export const entries: EntryGenerator = () => {
	return getAllDocSlugs().map((slug) => ({ slug }));
};

export const load: PageServerLoad = async ({ params }) => {
	const doc = await getDocBySlug(params.slug);
	if (!doc) {
		error(404, `Documentation page not found: ${params.slug}`);
	}
	return { doc };
};
