<svelte:head>
	<title>Terms of Use | opsocket</title>
	<meta
		name="description"
		content="Terms of use for the opsocket documentation website, code snippets, warranty disclaimers, and trademark notices."
	/>
</svelte:head>

<header class="mb-9">
	<div class="mb-4 flex items-center justify-between gap-2 text-sm text-[var(--ink-subtle)]">
		<div class="flex items-center gap-2">
			<a href="/" class="text-[var(--ink-subtle)] no-underline hover:text-[var(--ink)]">opsocket</a>
			<span>/</span>
			<a href="/legal/" class="text-[var(--ink-subtle)] no-underline hover:text-[var(--ink)]">Legal</a>
			<span>/</span>
			<span>Terms of Use</span>
		</div>
		<span>Effective: 2026-12-03</span>
	</div>
	<h1
		class="text-[clamp(1.85rem,3.5vw,2.5rem)] leading-[1.1] font-bold tracking-[-0.035em] text-[var(--ink)]"
	>
		Terms of Use
	</h1>
	<p class="mt-3.5 max-w-[62ch] text-[1.02rem] leading-relaxed text-[var(--ink-muted)]">
		Terms governing access to this documentation website and reuse of its examples and reference
		material.
	</p>
</header>

<div class="doc-prose max-w-none!">
	<h2>1. Open-source license</h2>
	<p>
		The <code>opsocket</code> Go library, example programs, Wire Protocol v1 specification, and
		documentation source published in
		<a href="https://github.com/onlyin32bit/opsocket" target="_blank" rel="noreferrer">
			github.com/onlyin32bit/opsocket
		</a>
		are made available under the <a href="/legal/license/">Apache License, Version 2.0</a>. You may
		copy, modify, and use code snippets from these pages in commercial and non-commercial projects
		subject to the terms of that license.
	</p>

	<h2>2. No warranty (provided "as is")</h2>
	<p>
		Consistent with Sections 7 and 8 of the Apache License 2.0, this documentation website and the
		<code>opsocket</code> software are provided on an <strong>"AS IS"</strong> basis, without
		warranties or conditions of any kind—whether express, implied, statutory, or otherwise—including
		implied warranties of merchantability, fitness for a particular purpose, accuracy, or
		non-infringement.
	</p>
	<p>
		You are solely responsible for verifying that any code, authentication flow, origin policy, or
		protocol configuration adapted from this site meets the security and reliability requirements of
		your application. Demo endpoints shown in examples (such as <code>/demo/session/:role</code> in
		<code>examples/board</code>) are explicitly for local illustration only and must not be deployed
		to production.
	</p>

	<h2>3. Limitation of liability</h2>
	<p>
		In no event and under no legal theory shall the <code>opsocket</code> authors or contributors be
		liable for any direct, indirect, special, incidental, consequential, or exemplary damages arising
		from the use of, or inability to use, this website or the <code>opsocket</code> library.
	</p>

	<h2>4. Trademarks &amp; third-party names</h2>
	<p>
		The Apache License 2.0 does not grant permission to use the trade names, trademarks, service
		marks, or product names of the licensor, except as required for reasonable and customary use in
		describing the origin of the work.
	</p>
	<p>
		Go, Fiber, Svelte, SvelteKit, TypeScript, Playwright, and Chromium are trademarks or project
		names of their respective owners. References to those projects on this site are solely for
		technical compatibility and documentation purposes and do not imply endorsement or affiliation.
	</p>

	<h2>5. External resources</h2>
	<p>
		This site links to third-party sites (including GitHub and pkg.go.dev) for source code, issue
		tracking, and package indexing. The <code>opsocket</code> project does not control and is not
		responsible for the availability or content of external websites.
	</p>
</div>
