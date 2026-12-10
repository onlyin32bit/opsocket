<script lang="ts">
	import { ChevronDown, ChevronRight } from '@lucide/svelte';
	import type { SidebarSection } from '$lib/docs/types';

	interface Props {
		sections: SidebarSection[];
		currentSlug: string;
		onNavigate?: () => void;
	}

	let { sections, currentSlug, onNavigate }: Props = $props();

	const navId = $props.id();
	let expanded = $state<Partial<Record<string, boolean>>>({});

	function shouldOpen(id: string) {
		return id === 'getting-started' || id === 'guides' || currentSlug.startsWith(`${id}/`);
	}
</script>

<nav aria-label="Documentation sections" class="flex flex-col gap-4 py-2">
	{#each sections as section (section.id)}
		{@const isOpen = expanded[section.id] ?? shouldOpen(section.id)}
		<div>
			<button type="button" onclick={() => (expanded[section.id] = !isOpen)}
				aria-expanded={isOpen} aria-controls={`${navId}-${section.id}`}
				class="flex min-h-10 w-full cursor-pointer items-center justify-between gap-2 rounded-sm px-2.5 text-left text-sm font-semibold hover:bg-[var(--surface)]">
				{section.title}
				{#if isOpen}<ChevronDown size={14} aria-hidden="true" />{:else}<ChevronRight size={14} aria-hidden="true" />{/if}
			</button>
			<ul id={`${navId}-${section.id}`} hidden={!isOpen}>
				{#each section.items as item (item.slug)}
					{@const active = item.slug === currentSlug}
					<li>
						<a href={`/docs/${item.slug}/`} onclick={onNavigate} aria-current={active ? 'page' : undefined}
							class="flex min-h-11 items-center justify-between gap-2 rounded-sm py-1.5 pr-2.5 pl-4 text-sm leading-snug lg:min-h-8 {active ? 'bg-[var(--accent-soft)] font-semibold text-[var(--accent)]' : 'text-[var(--ink-muted)] hover:bg-[var(--surface)] hover:text-[var(--ink)]'}">
							<span>{item.title}</span>
							{#if item.status && item.status !== 'stable'}<span class="text-[var(--ink-subtle)]">{item.status}</span>{/if}
						</a>
					</li>
				{/each}
			</ul>
		</div>
	{/each}
</nav>
