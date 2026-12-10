<script lang="ts">
	import type { Heading } from '$lib/docs/types';

	interface Props {
		headings: Heading[];
	}

	let { headings }: Props = $props();

	let activeId = $state<string>('');

	$effect(() => {
		const list = headings;
		activeId = list[0]?.id ?? '';
		if (list.length === 0) return;

		const elements = list
			.map((h) => document.getElementById(h.id))
			.filter((el): el is HTMLElement => el !== null);
		if (elements.length === 0) return;

		const observer = new IntersectionObserver(
			(entries) => {
				for (const entry of entries) {
					if (entry.isIntersecting) {
						activeId = entry.target.id;
						break;
					}
				}
			},
			{
				rootMargin: '-72px 0px -70% 0px',
				threshold: 0
			}
		);

		for (const el of elements) {
			observer.observe(el);
		}

		return () => observer.disconnect();
	});
</script>

{#if headings.length > 0}
	<aside aria-label="On this page" class="pb-6">
		<div class="mb-2 text-sm font-semibold text-[var(--ink)]">On this page</div>
		<ul>
			{#each headings as heading (heading.id)}
				{@const isActive = activeId === heading.id}
				<li class="relative">
					<a
						href={`#${heading.id}`}
						aria-current={isActive ? 'location' : undefined}
						class="quiet-link block py-1 text-sm leading-snug {heading.depth ===
						3
							? 'pl-3'
							: ''} {isActive
							? 'font-semibold text-[var(--accent)]'
							: 'text-[var(--ink-muted)] hover:text-[var(--ink)]'}"
					>
						{heading.text}
					</a>
				</li>
			{/each}
		</ul>
	</aside>
{/if}
