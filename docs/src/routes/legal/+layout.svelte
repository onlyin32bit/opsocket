<script lang="ts">
	import { page } from '$app/state';
	import SiteFooter from '$lib/components/SiteFooter.svelte';
	import TopBar from '$lib/components/TopBar.svelte';
	import { getContext } from 'svelte';
	import type { Snippet } from 'svelte';

	interface Props {
		children: Snippet;
	}

	let { children }: Props = $props();

	const search = getContext<{ open: () => void }>('opsocket-search');

	const LEGAL_NAV = [
		{ href: '/legal/', label: 'Overview' },
		{ href: '/legal/license/', label: 'Apache-2.0 License' },
		{ href: '/legal/privacy/', label: 'Privacy Policy' },
		{ href: '/legal/terms/', label: 'Terms of Use' },
		{ href: '/legal/security/', label: 'Security Policy' },
		{ href: '/legal/notices/', label: 'Third-Party Notices' }
	];

	const pathname = $derived(page.url.pathname);
</script>

<TopBar onOpenSearch={search.open} />

<div
	class="site-shell grid min-h-[70vh] grid-cols-1 lg:grid-cols-[12.5rem_minmax(0,1fr)] lg:gap-10 xl:gap-14"
>
	<aside
		class="lg:sticky lg:top-14 lg:max-h-[calc(100dvh-3.5rem)] lg:self-start lg:overflow-y-auto lg:pt-8"
	>
		<nav aria-label="Legal documents" class="py-3">
			<div class="px-2.5 pb-2 text-sm font-semibold">
				Legal &amp; Trust
			</div>
			<ul class="flex flex-wrap gap-1 lg:flex-col">
				{#each LEGAL_NAV as item (item.href)}
					{@const active = pathname === item.href}
					<li>
						<a
							href={item.href}
							aria-current={active ? 'page' : undefined}
							class="block rounded-sm px-2.5 py-2 text-sm {active
								? 'bg-[var(--accent-soft)] font-semibold text-[var(--accent)]'
								: 'text-[var(--ink-muted)] hover:bg-[var(--surface)] hover:text-[var(--ink)]'}"
						>
							<span>{item.label}</span>
						</a>
					</li>
				{/each}
			</ul>
		</nav>
	</aside>

	<main id="main-content" class="min-w-0 py-9 sm:py-12">
		<div class="max-w-[43rem]">
			{@render children()}
		</div>
	</main>
</div>

<SiteFooter />
