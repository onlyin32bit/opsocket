<script lang="ts">
	import { page } from '$app/state';
	import SiteFooter from '$lib/components/SiteFooter.svelte';
	import TopBar from '$lib/components/TopBar.svelte';
	import { getContext } from 'svelte';

	const search = getContext<{ open: () => void } | undefined>('opsocket-search');
	const status = $derived(page.status);
	const message = $derived(page.error?.message || 'The requested page could not be found.');
</script>

<svelte:head>
	<title>{status} | opsocket</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<TopBar onOpenSearch={() => search?.open()} />

<main
	id="main-content"
	class="mx-auto flex min-h-[calc(100vh-14rem)] max-w-[1440px] flex-col justify-center border-x border-[var(--rule)] px-6 py-16 sm:px-10 lg:px-14"
>
	<div class="max-w-xl">
		<div class="mb-4 flex items-center gap-3 font-mono text-[0.75rem] text-[var(--ink-subtle)]">
			<span class="inline-block h-2 w-2 bg-[var(--accent)]" aria-hidden="true"></span>
			<span>HTTP {status}</span>
			<span>/</span>
			<span>{page.url.pathname}</span>
		</div>

		<h1
			class="text-[clamp(3.25rem,8vw,5.5rem)] leading-[0.95] font-bold tracking-[-0.045em] text-[var(--ink)] tabular-nums"
		>
			{status}
		</h1>

		<p class="mt-5 text-[1.05rem] leading-relaxed text-[var(--ink-muted)]">
			{message}
		</p>

		<div class="mt-8 flex flex-wrap items-center gap-3">
			<a
				href="/"
				class="inline-flex h-11 items-center border border-[var(--ink)] bg-[var(--ink)] px-6 text-[0.875rem] font-medium text-[var(--bg)] no-underline transition-colors hover:border-[var(--accent)] hover:bg-[var(--accent)] hover:text-white"
			>
				Back to home
			</a>
			<a
				href="/docs/getting-started/introduction/"
				class="inline-flex h-11 items-center border border-[var(--rule-strong)] bg-transparent px-6 text-[0.875rem] font-medium text-[var(--ink)] no-underline transition-colors hover:bg-[var(--surface)]"
			>
				Read documentation
			</a>
		</div>
	</div>
</main>

<SiteFooter />
