import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = () => {
	const licenseText = readFileSync(resolve('..', 'LICENSE'), 'utf-8').trim();
	return {
		licenseText
	};
};
