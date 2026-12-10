<script lang="ts">
	import TableOfContents from '$lib/components/TableOfContents.svelte';
	import type { PageData } from './$types';

	interface Props {
		data: PageData;
	}

	let { data }: Props = $props();

	const doc = $derived(data.doc);

	function handleProseClick(event: MouseEvent) {
		const target = event.target as HTMLElement | null;
		const btn = target?.closest<HTMLButtonElement>('[data-copy-code]');
		if (!btn) return;
		const frame = btn.closest('.code-frame');
		const codeText = frame?.querySelector('pre code')?.textContent ?? '';
		if (!codeText) return;
		navigator.clipboard?.writeText(codeText).then(() => {
			btn.textContent = 'Copied';
			btn.dataset.copied = 'true';
			setTimeout(() => {
				btn.textContent = 'Copy';
				delete btn.dataset.copied;
			}, 1500);
		});
	}
</script>

<svelte:head>
	<title>{doc.meta.title} | opsocket docs</title>
	{#if doc.meta.description}
		<meta name="description" content={doc.meta.description} />
		<meta property="og:description" content={doc.meta.description} />
	{/if}
	<link rel="alternate" type="text/markdown" href={`/docs/${doc.meta.slug}.md`} />
	<meta property="og:type" content="article" />
	<meta property="og:site_name" content="opsocket" />
	<meta property="og:title" content={`${doc.meta.title} | opsocket docs`} />
	<meta name="twitter:card" content="summary" />
</svelte:head>

<div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_11rem] xl:gap-9">
	<article class="min-w-0 py-9 sm:py-12">
		<div class="mx-auto max-w-[43rem] xl:mx-0">
			<header class="mb-9">
				<div
					class="mb-4 flex flex-wrap items-center justify-between gap-2 text-sm text-[var(--ink-subtle)]"
				>
					<nav aria-label="Breadcrumb" class="flex items-center gap-2">
						<a href="/" class="text-[var(--ink-subtle)] no-underline hover:text-[var(--ink)]">
							opsocket
						</a>
						<span>/</span>
						<span>{doc.meta.sectionTitle}</span>
					</nav>
					<div class="flex items-center gap-3">
						{#if doc.meta.status && doc.meta.status !== 'stable'}
							<span class="border border-[var(--accent)] px-1.5 py-0.5 text-[var(--accent)]">
								{doc.meta.status}
							</span>
						{/if}
						<span>{doc.readingTimeMin} min read</span>
					</div>
				</div>

				<h1
					class="text-[clamp(2.1rem,4.8vw,3.25rem)] leading-[1.06] font-semibold tracking-[-0.035em] text-[var(--ink)]"
				>
					{doc.meta.title}
				</h1>

				{#if doc.meta.description}
					<p class="mt-4 max-w-[58ch] text-lg leading-relaxed text-[var(--ink-muted)]">
						{doc.meta.description}
					</p>
				{/if}
			</header>

			<!-- Rendered Markdown body -->
			<!-- svelte-ignore a11y_click_events_have_key_events -->
			<!-- svelte-ignore a11y_no_static_element_interactions -->
			<div class="doc-prose" onclick={handleProseClick}>
				{@html doc.html}
			</div>

			<!-- Document source footer & prev/next sequence -->
			<footer class="mt-14">
				<div
					class="mb-6 text-sm text-[var(--ink-subtle)]"
				>
					<a
						href={`https://github.com/onlyin32bit/opsocket/blob/main/${doc.meta.sourcePath}`}
						target="_blank"
						rel="noreferrer"
						class="text-[var(--ink-muted)] no-underline hover:text-[var(--accent)]"
					>
						Edit on GitHub
					</a>
				</div>

				<nav
					aria-label="Page navigation"
					class="grid grid-cols-1 gap-2 sm:grid-cols-2"
				>
					{#if doc.prev}
						<a
							href={`/docs/${doc.prev.slug}/`}
							class="group flex flex-col gap-1 rounded-sm bg-[var(--surface)] p-4 no-underline hover:bg-[var(--accent-soft)]"
						>
							<span class="text-sm text-[var(--ink-subtle)]">
								Previous — {doc.prev.sectionTitle}
							</span>
							<span
								class="text-[0.95rem] font-semibold text-[var(--ink)] group-hover:text-[var(--accent)]"
							>
								{doc.prev.title}
							</span>
						</a>
					{:else}
						<div class="hidden sm:block"></div>
					{/if}

					{#if doc.next}
						<a
							href={`/docs/${doc.next.slug}/`}
							class="group flex flex-col items-start gap-1 rounded-sm bg-[var(--surface)] p-4 no-underline hover:bg-[var(--accent-soft)] sm:items-end sm:text-right"
						>
							<span class="text-sm text-[var(--ink-subtle)]">
								Next — {doc.next.sectionTitle}
							</span>
							<span
								class="text-[0.95rem] font-semibold text-[var(--ink)] group-hover:text-[var(--accent)]"
							>
								{doc.next.title}
							</span>
						</a>
					{:else}
						<div></div>
					{/if}
				</nav>
			</footer>
		</div>
	</article>

	<div
		class="sticky top-14 hidden max-h-[calc(100dvh-3.5rem)] self-start overflow-y-auto pt-12 xl:block"
	>
		<TableOfContents headings={doc.headings} />
	</div>
</div>
