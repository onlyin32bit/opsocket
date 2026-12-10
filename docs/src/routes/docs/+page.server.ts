import { getFirstDocSlug } from '$lib/docs/content.server';
import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = () => {
	redirect(307, `/docs/${getFirstDocSlug()}/`);
};
