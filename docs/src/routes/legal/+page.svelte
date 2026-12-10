<script lang="ts">
	const legalPages = [
		{
			title: 'Apache-2.0 License',
			href: '/legal/license/',
			summary:
				'Full Apache License 2.0 text governing the opsocket Go module, examples, and documentation.'
		},
		{
			title: 'Privacy Policy',
			href: '/legal/privacy/',
			summary:
				'Zero cookies, zero analytics or third-party tracking scripts, self-hosted fonts, and local-only theme preference.'
		},
		{
			title: 'Terms of Use',
			href: '/legal/terms/',
			summary:
				'Terms governing use of this documentation website, code examples, warranty disclaimers, and trademarks.'
		},
		{
			title: 'Security Policy',
			href: '/legal/security/',
			summary:
				'How to privately report suspected vulnerabilities in opsocket via GitHub Security Advisories.'
		},
		{
			title: 'Third-Party Notices',
			href: '/legal/notices/',
			summary:
				'Open-source license attributions for opsocket Go dependencies and documentation site packages.'
		}
	];
</script>

<svelte:head>
	<title>Legal &amp; Trust | opsocket</title>
	<meta
		name="description"
		content="License, privacy policy, terms of use, security disclosure policy, and open-source notices for opsocket."
	/>
</svelte:head>

<header class="mb-9">
	<div class="mb-4 flex items-center gap-2 text-sm text-[var(--ink-subtle)]">
		<a href="/" class="text-[var(--ink-subtle)] no-underline hover:text-[var(--ink)]">opsocket</a>
		<span>/</span>
		<span>Legal</span>
	</div>
	<h1
		class="text-[clamp(1.85rem,3.5vw,2.5rem)] leading-[1.1] font-bold tracking-[-0.035em] text-[var(--ink)]"
	>
		Legal &amp; Trust
	</h1>
	<p class="mt-3.5 max-w-[62ch] text-[1.02rem] leading-relaxed text-[var(--ink-muted)]">
		Licensing, privacy commitments, terms of use, vulnerability reporting, and upstream open-source
		attributions for <code class="font-mono text-[0.9em]">github.com/onlyin32bit/opsocket</code> and
		its documentation website.
	</p>
</header>

<dl class="mb-10 grid grid-cols-1 gap-1 bg-[var(--rule)] sm:grid-cols-3">
	<div class="bg-[var(--surface-elevated)] p-5">
		<dt class="font-mono text-[0.7rem] text-[var(--ink-subtle)]">Software License</dt>
		<dd class="mt-1 font-mono text-[0.875rem] font-semibold text-[var(--ink)]">Apache-2.0</dd>
	</div>
	<div class="bg-[var(--surface-elevated)] p-5">
		<dt class="font-mono text-[0.7rem] text-[var(--ink-subtle)]">Tracking &amp; Cookies</dt>
		<dd class="mt-1 font-mono text-[0.875rem] font-semibold text-[var(--ink)]">None (static)</dd>
	</div>
	<div class="bg-[var(--surface-elevated)] p-5">
		<dt class="font-mono text-[0.7rem] text-[var(--ink-subtle)]">Maintainer</dt>
		<dd class="mt-1 font-mono text-[0.875rem] font-semibold text-[var(--ink)]">onlyin32bit</dd>
	</div>
</dl>

<div class="space-y-2">
	{#each legalPages as item (item.href)}
		<a
			href={item.href}
			class="group flex flex-col gap-1.5 rounded-sm bg-[var(--surface)] p-4 no-underline hover:bg-[var(--accent-soft)]"
		>
			<span class="font-semibold group-hover:text-[var(--accent)]">{item.title}</span>
			<p class="text-[0.875rem] leading-relaxed text-[var(--ink-muted)]">
				{item.summary}
			</p>
		</a>
	{/each}
</div>
