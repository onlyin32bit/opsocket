<script lang="ts">
	import Logo from './Logo.svelte';
</script>

<footer class="bg-[var(--surface)]">
	<div class="site-shell flex flex-wrap items-start justify-between gap-x-10 gap-y-6 py-9 sm:py-11">
		<div>
			<a href="/" class="display-type inline-flex items-center gap-2 text-xl font-semibold hover:text-[var(--accent)]">
				<Logo size={21} />
				opsocket
			</a>
			<p class="mt-2 text-sm text-[var(--ink-muted)]">Open source under the <a href="/legal/license/" class="quiet-link underline underline-offset-4">Apache 2.0 license</a>.</p>
		</div>
		<nav aria-label="Footer" class="flex flex-wrap gap-x-5 gap-y-3 pt-1 text-sm text-[var(--ink-muted)]">
			<a class="quiet-link" href="/docs/getting-started/introduction/">Docs</a>
			<a class="quiet-link" href="https://github.com/onlyin32bit/opsocket">GitHub</a>
			<a class="quiet-link" href="https://pkg.go.dev/github.com/onlyin32bit/opsocket">Go package</a>
			<a class="quiet-link" href="https://github.com/onlyin32bit/opsocket/blob/main/CHANGELOG.md">Changelog</a>
			<a class="quiet-link" href="/docs/project/roadmap/">Roadmap</a>
			<a class="quiet-link" href="/legal/">Legal &amp; Trust</a>
			<a class="quiet-link" href="/sitemap.xml">Sitemap</a>
			<a class="quiet-link" href="/llms.txt">Agent index</a>
		</nav>
	</div>
</footer>
