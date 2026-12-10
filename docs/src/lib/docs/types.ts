export interface DocMeta {
	slug: string;
	title: string;
	description: string;
	section: string;
	sectionTitle: string;
	sectionOrder: number;
	order: number;
	status?: 'stable' | 'draft' | 'planned';
	sourcePath: string;
}

export interface Heading {
	id: string;
	text: string;
	depth: 2 | 3;
}

export interface RenderedDoc {
	meta: DocMeta;
	html: string;
	headings: Heading[];
	prev: DocMeta | null;
	next: DocMeta | null;
	readingTimeMin: number;
}

export interface SidebarSection {
	id: string;
	number: string;
	title: string;
	items: DocMeta[];
}

export interface SearchEntry {
	slug: string;
	title: string;
	sectionTitle: string;
	description: string;
	headings: { id: string; text: string }[];
	excerpt: string;
	searchText: string;
}
