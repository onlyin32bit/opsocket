import matter from 'gray-matter';
import { renderMarkdown } from './markdown';
import type { DocMeta, RenderedDoc, SearchEntry, SidebarSection } from './types';

interface RawDocRecord {
	meta: DocMeta;
	body: string;
}

const SECTION_TITLES: Record<string, string> = {
	'getting-started': 'Getting Started',
	guides: 'Guides',
	'core-concepts': 'Core Concepts',
	typescript: 'TypeScript',
	'wire-protocol': 'Wire Protocol',
	'api-reference': 'API Reference',
	project: 'Project'
};

const SECTION_ORDER = new Map(Object.keys(SECTION_TITLES).map((id, index) => [id, index + 1]));

const rawFiles = import.meta.glob('/src/content/docs/**/*.md', {
	query: '?raw',
	import: 'default',
	eager: true
}) as Record<string, string>;

function stripNumericPrefix(segment: string): { order: number; clean: string } {
	const match = segment.match(/^(\d+)-(.+)$/);
	if (match) {
		return { order: Number.parseInt(match[1], 10), clean: match[2] };
	}
	return { order: 999, clean: segment };
}

function titleCase(slug: string): string {
	return slug
		.split('-')
		.map((part) => (part ? part[0].toUpperCase() + part.slice(1) : ''))
		.join(' ');
}

function loadRawRecords(): RawDocRecord[] {
	const records: RawDocRecord[] = [];

	for (const [filePath, rawContent] of Object.entries(rawFiles)) {
		const relative = filePath.replace(/^\/src\/content\/docs\//, '').replace(/\.md$/, '');
		const segments = relative.split('/');
		if (segments.length < 2) continue;

		const sectionParsed = stripNumericPrefix(segments[0]);
		const pageParsed = stripNumericPrefix(segments[segments.length - 1]);
		const middleSegments = segments.slice(1, -1).map((seg) => stripNumericPrefix(seg).clean);
		const slug = [sectionParsed.clean, ...middleSegments, pageParsed.clean].join('/');

		const { data, content } = matter(rawContent);
		const sectionTitle =
			typeof data.sectionTitle === 'string'
				? data.sectionTitle
				: (SECTION_TITLES[sectionParsed.clean] ?? titleCase(sectionParsed.clean));

		const status =
			data.status === 'stable' || data.status === 'draft' || data.status === 'planned'
				? data.status
				: undefined;

		records.push({
			meta: {
				slug,
				title: typeof data.title === 'string' ? data.title : titleCase(pageParsed.clean),
				description: typeof data.description === 'string' ? data.description : '',
				section: sectionParsed.clean,
				sectionTitle,
				sectionOrder: typeof data.sectionOrder === 'number'
					? data.sectionOrder
					: (SECTION_ORDER.get(sectionParsed.clean) ?? sectionParsed.order),
				order: typeof data.order === 'number' ? data.order : pageParsed.order,
				status,
				sourcePath: `docs/src/content/docs/${relative}.md`
			},
			body: content
		});
	}

	records.sort((a, b) => {
		if (a.meta.sectionOrder !== b.meta.sectionOrder) {
			return a.meta.sectionOrder - b.meta.sectionOrder;
		}
		if (a.meta.order !== b.meta.order) {
			return a.meta.order - b.meta.order;
		}
		return a.meta.slug.localeCompare(b.meta.slug);
	});

	return records;
}

const records = loadRawRecords();
const recordBySlug = new Map(records.map((record) => [record.meta.slug, record]));
const renderedCache = new Map<string, Promise<RenderedDoc>>();
let searchIndexCache: Promise<SearchEntry[]> | null = null;

export function getAllDocs(): DocMeta[] {
	return records.map((r) => r.meta);
}

export function getDocMarkdown(slug: string): { meta: DocMeta; body: string } | null {
	const record = recordBySlug.get(slug.replace(/^\/+|\/+$/g, ''));
	return record ? { meta: record.meta, body: record.body.trim() } : null;
}

export function getAllDocSlugs(): string[] {
	return records.map((r) => r.meta.slug);
}

export function getFirstDocSlug(): string {
	return records[0]?.meta.slug ?? 'getting-started/introduction';
}

export function getSidebarSections(): SidebarSection[] {
	const grouped = new Map<string, { order: number; title: string; items: DocMeta[] }>();

	for (const { meta } of records) {
		const existing = grouped.get(meta.section);
		if (existing) {
			existing.items.push(meta);
		} else {
			grouped.set(meta.section, {
				order: meta.sectionOrder,
				title: meta.sectionTitle,
				items: [meta]
			});
		}
	}

	return Array.from(grouped.entries())
		.sort((a, b) => a[1].order - b[1].order)
		.map(([id, group], index) => ({
			id,
			number: String(index + 1).padStart(2, '0'),
			title: group.title,
			items: group.items
		}));
}

export async function getDocBySlug(slug: string): Promise<RenderedDoc | null> {
	const normalized = slug.replace(/^\/+|\/+$/g, '');
	const record = recordBySlug.get(normalized);
	if (!record) return null;

	let cached = renderedCache.get(normalized);
	if (!cached) {
		cached = (async () => {
			const { html, headings, plainText } = await renderMarkdown(record.body);
			const index = records.findIndex((item) => item.meta.slug === normalized);
			const prev = index > 0 ? records[index - 1].meta : null;
			const next = index >= 0 && index < records.length - 1 ? records[index + 1].meta : null;
			const wordCount = plainText ? plainText.split(/\s+/).length : 0;
			const readingTimeMin = Math.max(1, Math.round(wordCount / 210));

			return {
				meta: record.meta,
				html,
				headings,
				prev,
				next,
				readingTimeMin
			};
		})();
		renderedCache.set(normalized, cached);
	}

	return cached;
}

export async function getSearchIndex(): Promise<SearchEntry[]> {
	if (!searchIndexCache) {
		searchIndexCache = Promise.all(
			records.map(async (record) => {
				const { headings, plainText } = await renderMarkdown(record.body);
				return {
					slug: record.meta.slug,
					title: record.meta.title,
					sectionTitle: record.meta.sectionTitle,
					description: record.meta.description,
					headings: headings.map((h) => ({ id: h.id, text: h.text })),
					excerpt: plainText.slice(0, 180) + (plainText.length > 180 ? '…' : ''),
					searchText: [
						record.meta.title,
						record.meta.sectionTitle,
						record.meta.description,
						headings.map((h) => h.text).join(' '),
						plainText
					]
						.join(' ')
						.toLowerCase()
				};
			})
		);
	}
	return searchIndexCache;
}
