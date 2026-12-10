<script lang="ts">
	import { page } from '$app/state';
	import Sidebar from '$lib/components/Sidebar.svelte';
	import SiteFooter from '$lib/components/SiteFooter.svelte';
	import TopBar from '$lib/components/TopBar.svelte';
	import { getContext } from 'svelte';
	import type { Snippet } from 'svelte';
	import type { LayoutData } from './$types';

	interface Props {
		data: LayoutData;
		children: Snippet;
	}

	let { data, children }: Props = $props();

	const search = getContext<{ open: () => void }>('opsocket-search');
	let mobileMenuOpen = $state(false);

	const currentSlug = $derived(page.url.pathname.replace(/^\/docs\//, '').replace(/\/$/, ''));
</script>

<TopBar
	onOpenSearch={search.open}
	showMobileMenu={true}
	{mobileMenuOpen}
	onToggleMobileMenu={() => (mobileMenuOpen = !mobileMenuOpen)}
/>

{#if mobileMenuOpen}
	<div
		class="fixed inset-0 top-14 z-30 bg-black/40 lg:hidden"
		role="presentation"
		onclick={() => (mobileMenuOpen = false)}
	>
		<div
			class="h-full w-72 max-w-[85vw] overflow-y-auto bg-[var(--bg)] px-4 py-3"
			role="presentation"
			onclick={(e) => e.stopPropagation()}
		>
			<Sidebar
				sections={data.sections}
				{currentSlug}
				onNavigate={() => (mobileMenuOpen = false)}
			/>
		</div>
	</div>
{/if}

<div class="site-shell grid min-h-[75vh] grid-cols-1 lg:grid-cols-[12.5rem_minmax(0,1fr)] lg:gap-10 xl:gap-14">
	<aside
		class="sticky top-14 hidden max-h-[calc(100dvh-3.5rem)] self-start overflow-y-auto pt-8 pb-6 lg:block"
	>
		<Sidebar sections={data.sections} {currentSlug} />
	</aside>

	<main id="main-content" class="min-w-0">
		{@render children()}
	</main>
</div>

<SiteFooter />
