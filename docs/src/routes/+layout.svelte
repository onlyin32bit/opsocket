<script lang="ts">
	import '../app.css';
	import { page } from '$app/state';
	import SearchModal from '$lib/components/SearchModal.svelte';
	import { setContext } from 'svelte';
	import type { Snippet } from 'svelte';
	import type { LayoutData } from './$types';

	interface Props {
		data: LayoutData;
		children: Snippet;
	}

	let { data, children }: Props = $props();
	const canonicalUrl = $derived(
		data?.siteOrigin && page.status === 200 ? `${data.siteOrigin}${page.url.pathname}` : null
	);

	let searchOpen = $state(false);

	function openSearch() {
		searchOpen = true;
	}

	function closeSearch() {
		searchOpen = false;
	}

	setContext('opsocket-search', {
		open: openSearch
	});

	function handleGlobalKeydown(event: KeyboardEvent) {
		if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
			event.preventDefault();
			searchOpen = !searchOpen;
			return;
		}
		if (
			event.key === '/' &&
			!searchOpen &&
			!(event.target instanceof HTMLInputElement) &&
			!(event.target instanceof HTMLTextAreaElement) &&
			!(event.target as HTMLElement | null)?.isContentEditable
		) {
			event.preventDefault();
			searchOpen = true;
		}
	}
</script>

<svelte:head>
	{#if canonicalUrl}
		<link rel="canonical" href={canonicalUrl} />
		<meta property="og:url" content={canonicalUrl} />
	{/if}
</svelte:head>

<svelte:window onkeydown={handleGlobalKeydown} />

<a
	href="#main-content"
	class="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 focus:border focus:border-[var(--accent)] focus:bg-[var(--surface-elevated)] focus:px-4 focus:py-2 focus:text-[0.8rem] focus:text-[var(--ink)]"
>
	Skip to content
</a>

{@render children()}

<SearchModal open={searchOpen} entries={data.searchIndex ?? []} onClose={closeSearch} />
