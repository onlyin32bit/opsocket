<script lang="ts">
	import type { PageData } from './$types';

	interface Props {
		data: PageData;
	}

	let { data }: Props = $props();

	let copied = $state(false);

	async function copyLicense() {
		try {
			await navigator.clipboard.writeText(data.licenseText);
			copied = true;
			setTimeout(() => {
				copied = false;
			}, 1600);
		} catch {
			// Ignore clipboard failures.
		}
	}
</script>

<svelte:head>
	<title>Apache-2.0 License | opsocket</title>
	<meta
		name="description"
		content="opsocket is licensed under the Apache License, Version 2.0. View the summary and full verbatim license text."
	/>
</svelte:head>

<header class="mb-9">
	<div class="mb-4 flex items-center gap-2 text-sm text-[var(--ink-subtle)]">
		<a href="/" class="text-[var(--ink-subtle)] no-underline hover:text-[var(--ink)]">opsocket</a>
		<span>/</span>
		<a href="/legal/" class="text-[var(--ink-subtle)] no-underline hover:text-[var(--ink)]">Legal</a>
		<span>/</span>
		<span>License</span>
	</div>
	<h1
		class="text-[clamp(1.85rem,3.5vw,2.5rem)] leading-[1.1] font-bold tracking-[-0.035em] text-[var(--ink)]"
	>
		Apache License 2.0
	</h1>
	<p class="mt-3.5 max-w-[62ch] text-[1.02rem] leading-relaxed text-[var(--ink-muted)]">
		The <code class="font-mono text-[0.9em]">opsocket</code> Go module, examples, and documentation are
		released under the Apache License, Version 2.0.
	</p>
</header>

<div class="doc-prose max-w-none!">
	<h2>Summary</h2>
	<p>
		This summary is provided for quick orientation only and is not legal advice. The verbatim license
		text below governs all use, modification, and redistribution.
	</p>

	<div class="table-wrap">
		<table>
			<thead>
				<tr>
					<th>Permissions</th>
					<th>Conditions</th>
					<th>Limitations</th>
				</tr>
			</thead>
			<tbody>
				<tr>
					<td>Commercial use, modification, distribution, patent use, private use</td>
					<td>Include the license and copyright notice; state significant changes</td>
					<td>No trademark grant, no warranty, no liability</td>
				</tr>
			</tbody>
		</table>
	</div>

	<h2>Full License Text</h2>
	<div class="code-frame">
		<div class="code-frame-bar">
			<span class="code-frame-label">LICENSE (SPDX: Apache-2.0)</span>
			<div class="code-frame-actions">
				<button
					type="button"
					class="code-copy-btn"
					data-copied={copied ? 'true' : undefined}
					onclick={copyLicense}
				>
					{copied ? 'Copied' : 'Copy'}
				</button>
			</div>
		</div>
		<div class="code-frame-body">
			<pre><code>{data.licenseText}</code></pre>
		</div>
	</div>
</div>
