<script lang="ts">
	import ProtocolSpecimen from '$lib/components/ProtocolSpecimen.svelte';
	import SiteFooter from '$lib/components/SiteFooter.svelte';
	import TopBar from '$lib/components/TopBar.svelte';
	import { Check, Copy } from '@lucide/svelte';
	import { getContext } from 'svelte';
	import type { PageData } from './$types';

	interface Props {
		data: PageData;
	}

	let { data }: Props = $props();

	const search = getContext<{ open: () => void }>('opsocket-search');

	let copiedInstall = $state(false);
	const installPrefix = 'go get github.com/';
	const installModule = 'onlyin32bit/opsocket@latest';
	const installCommand = installPrefix + installModule;

	async function copyInstall() {
		try {
			await navigator.clipboard.writeText(installCommand);
			copiedInstall = true;
			setTimeout(() => {
				copiedInstall = false;
			}, 1600);
		} catch {
			// Ignore clipboard failures in restricted environments.
		}
	}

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

	const readingPaths = [
		{
			title: 'Run a standalone server',
			description: 'Register a Go controller and listen on /ws without setting up Fiber yourself.',
			href: '/docs/getting-started/standalone-server/'
		},
		{
			title: 'Attach to Fiber',
			description: 'Add a WebSocket route to an app that already owns its HTTP server.',
			href: '/docs/getting-started/attach-to-fiber/'
		},
		{
			title: 'Connect from the browser',
			description: 'Match each reply to its request ID and handle live events separately.',
			href: '/docs/guides/browser-client/'
		},
		{
			title: 'Publish events',
			description: 'Send an update to the caller, a connection ID, a room, or every client.',
			href: '/docs/guides/publish-events/'
		}
	];
</script>

<svelte:head>
	<title>WebSocket Operations and Live Events for Go | opsocket</title>
	<meta
		name="description"
		content="Documentation and Wire Protocol v1 reference for opsocket: named request/response operations, rooms, heartbeats, bounded write queues, and TypeScript contract generation for Go + Fiber v2."
	/>
	<meta property="og:type" content="website" />
	<meta property="og:site_name" content="opsocket" />
	<meta property="og:title" content="WebSocket Operations and Live Events for Go | opsocket" />
	<meta
		property="og:description"
		content="Named request/response operations, rooms, heartbeats, bounded write queues, and Go-to-TypeScript contract generation for Fiber v2."
	/>
	<meta name="twitter:card" content="summary" />
</svelte:head>

<TopBar onOpenSearch={search.open} />

<main id="main-content" class="site-shell">
	<section class="grid items-center gap-7 pt-9 pb-12 sm:gap-12 sm:py-16 lg:grid-cols-[1.06fr_1fr] lg:gap-[5.5%] lg:py-20">
		<div class="min-w-0">
			<h1 class="text-[clamp(2.2rem,10.4vw,3.25rem)] leading-[1.02] font-semibold tracking-[-0.04em] lg:text-[clamp(3.25rem,5.3vw,4.75rem)]">
				Typed WebSocket calls for Go
			</h1>
			<p class="mt-6 max-w-[43ch] text-xl leading-[1.5] text-[var(--ink-muted)]">
				Handle named requests and live events over one WebSocket. Register your Go handlers once,
				then generate matching TypeScript types.
			</p>
			<div class="mt-7 flex flex-wrap items-center gap-x-5 gap-y-2">
				<a href={`/docs/${data.firstDocSlug}/`} class="inline-flex min-h-11 items-center rounded-sm bg-[var(--accent)] px-4 font-semibold text-[var(--on-accent)] hover:underline hover:underline-offset-4">
					Read the docs
				</a>
				<a href="/docs/wire-protocol/envelopes-and-opcodes/" class="quiet-link inline-flex min-h-11 items-center font-medium">
					Wire protocol v1
				</a>
			</div>
			<div data-ui class="mt-6 flex min-w-0 max-w-[30rem] items-center gap-2 rounded-sm bg-[var(--surface)] pl-3">
				<code class="min-w-0 flex-1 py-2 text-sm wrap-anywhere">{installPrefix}<wbr />{installModule}</code>
				<button type="button" onclick={copyInstall} aria-label="Copy go get command" class="grid size-11 shrink-0 cursor-pointer place-items-center rounded-sm text-[var(--ink-muted)] hover:text-[var(--accent)]">
					{#if copiedInstall}
						<Check size={16} aria-hidden="true" />
					{:else}
						<Copy size={16} aria-hidden="true" />
					{/if}
				</button>
				<span class="sr-only" aria-live="polite">{copiedInstall ? 'Install command copied' : ''}</span>
			</div>
			<p class="mt-2.5 text-base text-[var(--ink-muted)]">Go 1.25+ · Fiber v2</p>
		</div>
		<ProtocolSpecimen />
	</section>

	<section class="space-y-5 py-10 lg:py-14" aria-labelledby="reading-path-heading">
		<h2 id="reading-path-heading" class="text-[clamp(1.75rem,3.3vw,2.6rem)] leading-tight font-semibold tracking-[-0.03em]">Start with a task</h2>
		<ul class="grid gap-x-8 gap-y-5 sm:grid-cols-2 lg:grid-cols-4">
			{#each readingPaths as path (path.href)}
				<li>
					<a href={path.href} class="quiet-link display-type inline-flex min-h-11 items-center text-lg font-semibold">{path.title}</a>
					<p class="leading-relaxed text-[var(--ink-muted)]">{path.description}</p>
				</li>
			{/each}
		</ul>
	</section>

	<section class="grid gap-7 py-10 md:grid-cols-[1fr_1fr] lg:gap-[7%] lg:py-16" aria-labelledby="contract-heading">
		<div>
			<h2 id="contract-heading" class="text-[clamp(1.75rem,3.3vw,2.6rem)] leading-tight font-semibold tracking-[-0.03em]">
				From Go to TypeScript
			</h2>
			<p class="mt-4 max-w-[46ch] leading-relaxed text-[var(--ink-muted)]">
				A registered controller exposes its matching methods as <code>Namespace.Method</code>.
				Run <code>WriteTypeScript</code> with the same registry to emit request, response, and event types
				without starting the server.
			</p>
			<a class="quiet-link mt-4 inline-block font-medium text-[var(--accent)]" href="/docs/typescript/contract-generation/">Generate your contract</a>
			<a class="quiet-link mt-3 block font-medium text-[var(--ink-muted)]" href="/docs/typescript/use-generated-types/">Use the types in a client</a>
		</div>
		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<!-- svelte-ignore a11y_no_static_element_interactions -->
		<div data-ui class="doc-prose min-w-0 max-w-none!" onclick={handleProseClick}>
			{@html data.quickstartHtml}
		</div>
	</section>

	<section class="grid gap-6 pt-10 pb-16 lg:grid-cols-[1fr_2fr] lg:gap-[7%] lg:pt-16 lg:pb-22" aria-labelledby="index-heading">
		<div>
			<h2 id="index-heading" class="text-[clamp(1.75rem,3.3vw,2.6rem)] leading-tight font-semibold tracking-[-0.03em]">Documentation</h2>
			<button type="button" onclick={search.open} class="quiet-link mt-2 inline-flex min-h-11 cursor-pointer items-center font-medium text-[var(--accent)]">Search the docs</button>
		</div>
		<div class="grid gap-x-6 gap-y-8 sm:grid-cols-2 xl:grid-cols-3">
			{#each data.sections as section (section.id)}
				<div>
					<h3 class="text-lg font-semibold">{section.title}</h3>
					<ul class="mt-2 space-y-2">
						{#each section.items as item (item.slug)}
							<li>
								<a href={`/docs/${item.slug}/`} class="quiet-link text-[var(--ink-muted)]">{item.title}</a>
								{#if item.status && item.status !== 'stable'}
									<span class="ml-1 text-sm text-[var(--ink-subtle)]">{item.status}</span>
								{/if}
							</li>
						{/each}
					</ul>
				</div>
			{/each}
		</div>
	</section>
</main>

<SiteFooter />
