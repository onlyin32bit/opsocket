import GithubSlugger from 'github-slugger';
import { Marked, type Tokens } from 'marked';
import { createHighlighter, type Highlighter } from 'shiki';
import type { Heading } from './types';

let highlighterPromise: Promise<Highlighter> | null = null;

function getHighlighter(): Promise<Highlighter> {
	if (!highlighterPromise) {
		highlighterPromise = createHighlighter({
			themes: ['github-light', 'github-dark-default'],
			langs: ['go', 'json', 'typescript', 'javascript', 'bash', 'shell', 'yaml', 'text']
		});
	}
	return highlighterPromise;
}

function escapeHtml(value: string): string {
	return value
		.replaceAll('&', '&amp;')
		.replaceAll('<', '&lt;')
		.replaceAll('>', '&gt;')
		.replaceAll('"', '&quot;')
		.replaceAll("'", '&#39;');
}

const SUPPORTED_LANGS: Record<string, true> = {
	go: true,
	json: true,
	typescript: true,
	javascript: true,
	bash: true,
	shell: true,
	yaml: true,
	text: true
};

const LANG_ALIASES: Record<string, string> = {
	ts: 'typescript',
	js: 'javascript',
	sh: 'bash',
	zsh: 'bash',
	golang: 'go',
	yml: 'yaml',
	txt: 'text',
	plaintext: 'text'
};

function parseCodeInfo(rawLang?: string): { lang: string; title: string | null } {
	if (!rawLang) {
		return { lang: 'text', title: null };
	}
	const trimmed = rawLang.trim();
	const titleMatch = trimmed.match(/title="([^"]+)"/);
	const title = titleMatch ? titleMatch[1] : null;
	const langToken = trimmed.split(/\s+/)[0]?.toLowerCase() || 'text';
	const resolved = LANG_ALIASES[langToken] ?? langToken;
	return {
		lang: SUPPORTED_LANGS[resolved] ? resolved : 'text',
		title
	};
}

const CALLOUT_LABELS: Record<string, { label: string; kind: string }> = {
	NOTE: { label: 'Note', kind: 'note' },
	TIP: { label: 'Tip', kind: 'tip' },
	WARNING: { label: 'Warning', kind: 'warning' },
	STATUS: { label: 'Status', kind: 'status' }
};

export async function renderMarkdown(source: string): Promise<{
	html: string;
	headings: Heading[];
	plainText: string;
}> {
	const highlighter = await getHighlighter();
	const slugger = new GithubSlugger();
	const headings: Heading[] = [];

	const marked = new Marked({
		gfm: true,
		breaks: false
	});

	marked.use({
		renderer: {
			heading(this, token: Tokens.Heading) {
				const rendered = this.parser.parseInline(token.tokens);
				const plain = rendered.replace(/<[^>]+>/g, '').trim();
				const id = slugger.slug(plain);

				if (token.depth === 2 || token.depth === 3) {
					headings.push({
						id,
						text: plain,
						depth: token.depth
					});
				}

				const tag = `h${token.depth}`;
				if (token.depth >= 2 && token.depth <= 4) {
					return `<${tag} id="${id}" class="doc-heading"><a class="heading-anchor" href="#${id}" aria-label="Link to ${escapeHtml(plain)}">#</a><span>${rendered}</span></${tag}>\n`;
				}
				return `<${tag} id="${id}">${rendered}</${tag}>\n`;
			},

			code(token: Tokens.Code) {
				const { lang, title } = parseCodeInfo(token.lang);
				const highlighted = highlighter.codeToHtml(token.text, {
					lang,
					themes: {
						light: 'github-light',
						dark: 'github-dark-default'
					},
					defaultColor: false
				});
				const label = title ? escapeHtml(title) : escapeHtml(lang);
				const langBadge = title ? `<span class="code-frame-lang">${escapeHtml(lang)}</span>` : '';
				return `<div class="code-frame" data-lang="${escapeHtml(lang)}"><div class="code-frame-bar"><span class="code-frame-label">${label}</span><div class="code-frame-actions">${langBadge}<button type="button" class="code-copy-btn" data-copy-code>Copy</button></div></div><div class="code-frame-body">${highlighted}</div></div>\n`;
			},

			blockquote(this, token: Tokens.Blockquote) {
				const inner = this.parser.parse(token.tokens);
				const match = inner.match(
					/^<p>\[!(NOTE|TIP|WARNING|STATUS)\]\s*(?:<br\s*\/?>|\n)?([\s\S]*?)<\/p>([\s\S]*)$/i
				);
				if (match) {
					const key = match[1].toUpperCase();
					const config = CALLOUT_LABELS[key] ?? CALLOUT_LABELS.NOTE;
					const firstBody = match[2].trim();
					const rest = match[3] ?? '';
					const content = (firstBody ? `<p>${firstBody}</p>` : '') + rest;
					return `<aside class="callout callout-${config.kind}" role="note"><div class="callout-title">${config.label}</div><div class="callout-body">${content}</div></aside>\n`;
				}
				return `<blockquote>${inner}</blockquote>\n`;
			},

			table(this, token: Tokens.Table) {
				let header = '';
				let cell = '';
				for (let j = 0; j < token.header.length; j++) {
					cell += this.tablecell(token.header[j]);
				}
				header += this.tablerow({ text: cell });

				let body = '';
				for (let j = 0; j < token.rows.length; j++) {
					const row = token.rows[j];
					cell = '';
					for (let k = 0; k < row.length; k++) {
						cell += this.tablecell(row[k]);
					}
					body += this.tablerow({ text: cell });
				}
				const tbody = body ? `<tbody>${body}</tbody>` : '';
				return `<div class="table-wrap"><table><thead>${header}</thead>${tbody}</table></div>\n`;
			},

			link(this, token: Tokens.Link) {
				const text = this.parser.parseInline(token.tokens);
				const href = token.href ?? '#';
				const isExternal = /^https?:\/\//i.test(href);
				const titleAttr = token.title ? ` title="${escapeHtml(token.title)}"` : '';
				if (isExternal) {
					return `<a href="${escapeHtml(href)}"${titleAttr} target="_blank" rel="noreferrer">${text}</a>`;
				}
				return `<a href="${escapeHtml(href)}"${titleAttr}>${text}</a>`;
			}
		}
	});

	const html = await marked.parse(source);
	const plainText = source
		.replace(/```[\s\S]*?```/g, ' ')
		.replace(/`([^`]+)`/g, '$1')
		.replace(/\[([^\]]+)\]\([^)]+\)/g, '$1')
		.replace(/[#>*_~|]/g, ' ')
		.replace(/\s+/g, ' ')
		.trim();

	return { html, headings, plainText };
}
