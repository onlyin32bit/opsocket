<svelte:head>
	<title>Privacy Policy | opsocket</title>
	<meta
		name="description"
		content="Privacy policy for the opsocket documentation website: no cookies, no analytics trackers, self-hosted fonts, and local-only theme preference."
	/>
</svelte:head>

<header class="mb-9">
	<div class="mb-4 flex items-center justify-between gap-2 text-sm text-[var(--ink-subtle)]">
		<div class="flex items-center gap-2">
			<a href="/" class="text-[var(--ink-subtle)] no-underline hover:text-[var(--ink)]">opsocket</a>
			<span>/</span>
			<a href="/legal/" class="text-[var(--ink-subtle)] no-underline hover:text-[var(--ink)]">Legal</a>
			<span>/</span>
			<span>Privacy Policy</span>
		</div>
		<span>Effective: 2026-12-03</span>
	</div>
	<h1
		class="text-[clamp(1.85rem,3.5vw,2.5rem)] leading-[1.1] font-bold tracking-[-0.035em] text-[var(--ink)]"
	>
		Privacy Policy
	</h1>
	<p class="mt-3.5 max-w-[62ch] text-[1.02rem] leading-relaxed text-[var(--ink-muted)]">
		This documentation website is a static open-source manual. It is designed to operate without
		collecting personal data.
	</p>
</header>

<div class="doc-prose max-w-none!">
	<h2>Summary</h2>
	<ul>
		<li><strong>No cookies:</strong> This site does not set HTTP or JavaScript cookies.</li>
		<li>
			<strong>No analytics or advertising trackers:</strong> No third-party analytics pixels,
			fingerprinting scripts, or ad networks are loaded.
		</li>
		<li>
			<strong>Self-hosted assets:</strong> Typefaces (IBM Plex Sans and IBM Plex Mono) and search
			indexes are bundled with the static site—no external font CDNs are contacted.
		</li>
		<li>
			<strong>Client-side search:</strong> The <code>⌘K</code> search modal runs entirely in your
			browser against the prerendered index; search queries never leave your device.
		</li>
	</ul>

	<h2>Local browser storage</h2>
	<p>
		When you toggle between light and dark mode, the site stores a single preference key in your
		browser's <code>localStorage</code> so your choice persists across page loads:
	</p>

	<div class="table-wrap">
		<table>
			<thead>
				<tr>
					<th>Storage key</th>
					<th>Possible values</th>
					<th>Purpose</th>
					<th>Sent to server?</th>
				</tr>
			</thead>
			<tbody>
				<tr>
					<td><code>opsocket-theme</code></td>
					<td><code>light</code> | <code>dark</code></td>
					<td>Remember your selected color theme</td>
					<td>Never</td>
				</tr>
			</tbody>
		</table>
	</div>

	<p>
		You can clear this key at any time using your browser's site data settings. If
		<code>localStorage</code> is blocked or disabled, the site falls back to your operating system's
		<code>prefers-color-scheme</code> setting.
	</p>

	<h2>Infrastructure &amp; server logs</h2>
	<p>
		Like any static website, the hosting provider serving these files (for example GitHub Pages,
		Cloudflare Pages, or Vercel) may temporarily process standard HTTP request metadata—such as IP
		address, user agent, requested URL, and timestamp—for routing, DDoS mitigation, and abuse
		prevention according to that host's own privacy policy. The <code>opsocket</code> project does not
		collect, store, or sell visitor logs.
	</p>

	<h2>External links</h2>
	<p>
		Pages on this site link to external services including
		<a href="https://github.com/onlyin32bit/opsocket" target="_blank" rel="noreferrer">GitHub</a> and
		<a href="https://pkg.go.dev/github.com/onlyin32bit/opsocket" target="_blank" rel="noreferrer">pkg.go.dev</a>.
		When you follow an external link, that destination's privacy policy applies.
	</p>

	<h2>Changes &amp; contact</h2>
	<p>
		Material changes to this policy will be recorded in the repository history alongside an updated
		effective date above. If you have privacy questions regarding this site, open an issue on the
		<a href="https://github.com/onlyin32bit/opsocket/issues" target="_blank" rel="noreferrer">
			opsocket GitHub repository
		</a>.
	</p>
</div>
