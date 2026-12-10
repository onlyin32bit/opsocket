<script lang="ts">
	import { page } from '$app/state';
	import Logo from './Logo.svelte';
	import { Menu, Moon, Search, Sun, X } from '@lucide/svelte';
	import { onMount } from 'svelte';

	interface Props {
		onOpenSearch: () => void;
		mobileMenuOpen?: boolean;
		onToggleMobileMenu?: () => void;
		showMobileMenu?: boolean;
	}

	let {
		onOpenSearch,
		mobileMenuOpen = false,
		onToggleMobileMenu,
		showMobileMenu = false
	}: Props = $props();

	let theme = $state<'light' | 'dark'>('light');

	onMount(() => {
		const current = document.documentElement.dataset.theme;
		theme = current === 'dark' ? 'dark' : 'light';
	});

	function toggleTheme() {
		theme = theme === 'dark' ? 'light' : 'dark';
		document.documentElement.dataset.theme = theme;
		try {
			localStorage.setItem('opsocket-theme', theme);
		} catch {
			// Ignore storage errors in restricted contexts.
		}
	}

	const pathname = $derived(page.url.pathname);
	const isDocs = $derived(pathname.startsWith('/docs'));
	const isProtocol = $derived(pathname.startsWith('/docs/wire-protocol'));
	const isApi = $derived(pathname.startsWith('/docs/api-reference'));
</script>

<header class="sticky top-0 z-40 bg-[var(--bg)]">
	<div class="site-shell flex h-14 items-center justify-between gap-2 sm:gap-5">
		<div class="flex min-w-0 items-center gap-1 sm:gap-5">
			{#if showMobileMenu && onToggleMobileMenu}
				<button type="button" onclick={onToggleMobileMenu}
					aria-label={mobileMenuOpen ? 'Close navigation menu' : 'Open navigation menu'}
					aria-expanded={mobileMenuOpen} class="grid size-11 shrink-0 cursor-pointer place-items-center text-[var(--ink-muted)] hover:text-[var(--accent)] lg:hidden">
					{#if mobileMenuOpen}<X size={19} aria-hidden="true" />{:else}<Menu size={19} aria-hidden="true" />{/if}
				</button>
			{/if}

			<a href="/" class="display-type flex min-h-11 shrink-0 items-center gap-2 text-[1.25rem] font-semibold tracking-tight hover:text-[var(--accent)]">
				<Logo size={21} class="shrink-0" />
				opsocket
			</a>

			<nav aria-label="Primary" class="hidden items-center gap-4 text-sm font-medium md:flex lg:gap-6">
				<a href="/docs/getting-started/introduction/" aria-current={isDocs && !isProtocol && !isApi ? 'true' : undefined}
					class="quiet-link inline-flex min-h-11 items-center text-[var(--ink-muted)] aria-[current=true]:text-[var(--accent)]">Docs</a>
				<a href="/docs/wire-protocol/envelopes-and-opcodes/" aria-current={isProtocol ? 'true' : undefined}
					class="quiet-link inline-flex min-h-11 items-center text-[var(--ink-muted)] aria-[current=true]:text-[var(--accent)]">Wire Protocol</a>
				<a href="/docs/api-reference/socket-and-attach/" aria-current={isApi ? 'true' : undefined}
					class="quiet-link inline-flex min-h-11 items-center text-[var(--ink-muted)] aria-[current=true]:text-[var(--accent)]">API Reference</a>
			</nav>
		</div>

		<div class="flex shrink-0 items-center sm:gap-2">
			<button type="button" onclick={onOpenSearch} aria-label="Search docs"
				class="flex min-h-11 min-w-11 cursor-pointer items-center justify-center gap-2 rounded-sm px-2 text-sm text-[var(--ink-muted)] hover:bg-[var(--surface)] hover:text-[var(--ink)]">
				<Search size={17} aria-hidden="true" />
				<span class="hidden lg:inline">Search</span>
			</button>
			<button type="button" onclick={toggleTheme}
				aria-label={theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
				class="grid size-11 cursor-pointer place-items-center rounded-sm text-[var(--ink-muted)] hover:bg-[var(--surface)] hover:text-[var(--ink)]">
				{#if theme === 'dark'}<Sun size={18} aria-hidden="true" />{:else}<Moon size={18} aria-hidden="true" />{/if}
			</button>
			<a href="https://github.com/onlyin32bit/opsocket" target="_blank" rel="noreferrer"
				class="quiet-link hidden min-h-11 items-center px-2 text-sm font-medium text-[var(--ink-muted)] sm:inline-flex">GitHub</a>
		</div>
	</div>
</header>
