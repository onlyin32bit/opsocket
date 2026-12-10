<script lang="ts">
	import { goto } from '$app/navigation';
	import { Search, X } from '@lucide/svelte';
	import type { SearchEntry } from '$lib/docs/types';

	interface Props {
		open: boolean;
		entries: SearchEntry[];
		onClose: () => void;
	}

	let { open, entries, onClose }: Props = $props();

	let query = $state('');
	let selectedIndex = $state(0);
	let inputEl = $state<HTMLInputElement | null>(null);

	interface RankedResult {
		entry: SearchEntry;
		matchedHeading: { id: string; text: string } | null;
		score: number;
	}

	const results = $derived.by<RankedResult[]>(() => {
		const q = query.trim().toLowerCase();
		if (!q) {
			return entries.slice(0, 8).map((entry) => ({
				entry,
				matchedHeading: null,
				score: 0
			}));
		}

		const tokens = q.split(/\s+/).filter(Boolean);
		const ranked: RankedResult[] = [];

		for (const entry of entries) {
			if (!tokens.every((token) => entry.searchText.includes(token))) {
				continue;
			}
			let score = 1;
			const titleLower = entry.title.toLowerCase();
			if (titleLower === q) score += 100;
			else if (titleLower.includes(q)) score += 50;
			else if (tokens.every((t) => titleLower.includes(t))) score += 30;

			let matchedHeading: { id: string; text: string } | null = null;
			for (const heading of entry.headings) {
				if (heading.text.toLowerCase().includes(q)) {
					matchedHeading = heading;
					score += 20;
					break;
				}
			}
			if (entry.description.toLowerCase().includes(q)) score += 10;

			ranked.push({ entry, matchedHeading, score });
		}

		ranked.sort((a, b) => b.score - a.score);
		return ranked.slice(0, 10);
	});

	$effect(() => {
		if (open) {
			query = '';
			selectedIndex = 0;
			queueMicrotask(() => inputEl?.focus());
		}
	});

	$effect(() => {
		if (selectedIndex >= results.length) {
			selectedIndex = Math.max(0, results.length - 1);
		}
	});

	function openResult(result: RankedResult) {
		const hash = result.matchedHeading ? `#${result.matchedHeading.id}` : '';
		onClose();
		goto(`/docs/${result.entry.slug}/${hash}`);
	}

	function handleKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			event.preventDefault();
			onClose();
			return;
		}
		if (event.key === 'ArrowDown') {
			event.preventDefault();
			if (results.length > 0) {
				selectedIndex = (selectedIndex + 1) % results.length;
			}
			return;
		}
		if (event.key === 'ArrowUp') {
			event.preventDefault();
			if (results.length > 0) {
				selectedIndex = (selectedIndex - 1 + results.length) % results.length;
			}
			return;
		}
		if (event.key === 'Enter' && results[selectedIndex]) {
			event.preventDefault();
			openResult(results[selectedIndex]);
		}
	}
</script>

{#if open}
	<div
		class="fixed inset-0 z-50 flex items-start justify-center bg-black/50 px-4 pt-[12vh]"
		role="dialog"
		aria-modal="true"
		aria-label="Search documentation"
		tabindex="-1"
		onclick={(e) => {
			if (e.target === e.currentTarget) onClose();
		}}
		onkeydown={handleKeydown}
	>
		<div
			class="w-full max-w-xl overflow-hidden rounded-md bg-[var(--surface-elevated)] shadow-xl"
		>
			<div class="flex items-center border-b border-[var(--rule)] px-4">
				<Search size={16} strokeWidth={1.75} class="shrink-0 text-[var(--ink-subtle)]" />
				<input
					bind:this={inputEl}
					bind:value={query}
					type="search"
					aria-label="Search documentation"
					placeholder="Search documentation…"
					class="h-13 w-full bg-transparent px-3 text-[0.9375rem] text-[var(--ink)] placeholder:text-[var(--ink-subtle)] focus-visible:outline-offset-[-2px]"
				/>
				<button
					type="button"
					onclick={onClose}
					aria-label="Close search"
					class="flex size-11 shrink-0 cursor-pointer items-center justify-center text-[var(--ink-subtle)] hover:text-[var(--ink)]"
				>
					<X size={16} strokeWidth={1.75} />
				</button>
			</div>

			<div class="max-h-[55vh] overflow-y-auto">
				{#if results.length === 0}
					<div class="px-5 py-10 text-center text-[0.875rem] text-[var(--ink-muted)]">
						No matching pages for <span class="font-mono text-[var(--ink)]">"{query}"</span>. Try
						searching for <span class="font-mono">AttachOptions</span>,
						<span class="font-mono">WriteTypeScript</span>, or <span class="font-mono">Heartbeat</span>.
					</div>
				{:else}
					<ul>
						{#each results as result, idx (result.entry.slug)}
							{@const isSelected = idx === selectedIndex}
							<li class="border-b border-[var(--rule)] last:border-b-0">
								<button
									type="button"
									onmouseenter={() => (selectedIndex = idx)}
									onclick={() => openResult(result)}
									class="relative flex w-full flex-col gap-1 px-5 py-3.5 text-left transition-colors {isSelected
										? 'bg-[var(--surface)]'
										: 'hover:bg-[var(--surface)]/60'}"
								>
									{#if isSelected}
										<span
											class="absolute top-0 bottom-0 left-0 w-[3px] bg-[var(--accent)]"
											aria-hidden="true"
										></span>
									{/if}
									<div class="flex items-center justify-between gap-3">
										<span class="text-[0.9rem] font-semibold text-[var(--ink)]">
											{result.entry.title}
										</span>
										<span class="text-sm text-[var(--ink-subtle)]">
											{result.entry.sectionTitle}
										</span>
									</div>
									{#if result.matchedHeading}
										<div class="text-sm text-[var(--accent)]">
											# {result.matchedHeading.text}
										</div>
									{:else if result.entry.description}
										<p class="line-clamp-1 text-[0.8rem] text-[var(--ink-muted)]">
											{result.entry.description}
										</p>
									{/if}
								</button>
							</li>
						{/each}
					</ul>
				{/if}
			</div>

			<div
				class="flex items-center justify-between border-t border-[var(--rule)] bg-[var(--surface)] px-4 py-2 text-sm text-[var(--ink-subtle)]"
			>
				<div class="flex items-center gap-4">
					<span>↑↓ navigate</span>
					<span>↵ open</span>
					<span>esc close</span>
				</div>
				<span>{results.length} results</span>
			</div>
		</div>
	</div>
{/if}
