<script lang="ts">
	const goDeps = [
		{
			name: 'github.com/gofiber/fiber/v2',
			version: 'v2.52.13',
			license: 'MIT',
			url: 'https://github.com/gofiber/fiber'
		},
		{
			name: 'github.com/gofiber/contrib/websocket',
			version: 'v1.3.4',
			license: 'MIT',
			url: 'https://github.com/gofiber/contrib'
		},
		{
			name: 'github.com/fasthttp/websocket',
			version: 'v1.5.8',
			license: 'BSD-2-Clause',
			url: 'https://github.com/fasthttp/websocket'
		},
		{
			name: 'github.com/google/uuid',
			version: 'v1.6.0',
			license: 'BSD-3-Clause',
			url: 'https://github.com/google/uuid'
		}
	];

	const docsDeps = [
		{ name: 'Svelte & SvelteKit', license: 'MIT', url: 'https://svelte.dev' },
		{ name: 'Tailwind CSS', license: 'MIT', url: 'https://tailwindcss.com' },
		{ name: 'Vite', license: 'MIT', url: 'https://vite.dev' },
		{ name: 'Shiki', license: 'MIT', url: 'https://shiki.style' },
		{ name: 'Marked', license: 'MIT', url: 'https://marked.js.org' },
		{ name: 'gray-matter', license: 'MIT', url: 'https://github.com/jonschlinkert/gray-matter' },
		{ name: 'github-slugger', license: 'ISC', url: 'https://github.com/Flet/github-slugger' },
		{ name: 'Outfit (@fontsource)', license: 'SIL OFL 1.1', url: 'https://github.com/Outfitio/Outfit-Fonts' },
		{ name: 'Lucide Icons (@lucide/svelte)', license: 'ISC', url: 'https://lucide.dev' },
		{
			name: 'IBM Plex Sans & IBM Plex Mono (@fontsource)',
			license: 'SIL OFL 1.1',
			url: 'https://github.com/IBM/plex'
		}
	];
</script>

<svelte:head>
	<title>Third-Party Notices | opsocket</title>
	<meta
		name="description"
		content="Open-source software notices and license attributions for opsocket Go dependencies and documentation site packages."
	/>
</svelte:head>

<header class="mb-9">
	<div class="mb-4 flex items-center gap-2 text-sm text-[var(--ink-subtle)]">
		<a href="/" class="text-[var(--ink-subtle)] no-underline hover:text-[var(--ink)]">opsocket</a>
		<span>/</span>
		<a href="/legal/" class="text-[var(--ink-subtle)] no-underline hover:text-[var(--ink)]">Legal</a>
		<span>/</span>
		<span>Third-Party Notices</span>
	</div>
	<h1
		class="text-[clamp(1.85rem,3.5vw,2.5rem)] leading-[1.1] font-bold tracking-[-0.035em] text-[var(--ink)]"
	>
		Third-Party Notices
	</h1>
	<p class="mt-3.5 max-w-[62ch] text-[1.02rem] leading-relaxed text-[var(--ink-muted)]">
		Open-source packages used directly by the <code class="font-mono text-[0.9em]">opsocket</code> Go
		module and this documentation website.
	</p>
</header>

<div class="doc-prose max-w-none!">
	<h2>Go module dependencies</h2>
	<p>
		Direct dependencies declared in <code>go.mod</code> for
		<code>github.com/onlyin32bit/opsocket</code>:
	</p>

	<div class="table-wrap">
		<table>
			<thead>
				<tr>
					<th>Module</th>
					<th>Version</th>
					<th>License</th>
				</tr>
			</thead>
			<tbody>
				{#each goDeps as dep (dep.name)}
					<tr>
						<td>
							<a href={dep.url} target="_blank" rel="noreferrer"><code>{dep.name}</code></a>
						</td>
						<td><code>{dep.version}</code></td>
						<td>{dep.license}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>

	<h2>Documentation website dependencies</h2>
	<p>
		This static site is built with the following open-source libraries, icon sets, and typefaces:
	</p>

	<div class="table-wrap">
		<table>
			<thead>
				<tr>
					<th>Project</th>
					<th>License</th>
				</tr>
			</thead>
			<tbody>
				{#each docsDeps as dep (dep.name)}
					<tr>
						<td>
							<a href={dep.url} target="_blank" rel="noreferrer">{dep.name}</a>
						</td>
						<td>{dep.license}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>

	<p>
		Complete transitive dependency graphs and exact versions are recorded in <code>go.sum</code> and
		<code>docs/pnpm-lock.yaml</code> in the repository.
	</p>
</div>
