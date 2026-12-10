<svelte:head>
	<title>Security Policy | opsocket</title>
	<meta
		name="description"
		content="How to privately report security vulnerabilities in opsocket via GitHub private vulnerability reporting."
	/>
</svelte:head>

<header class="mb-9">
	<div class="mb-4 flex items-center justify-between gap-2 text-sm text-[var(--ink-subtle)]">
		<div class="flex items-center gap-2">
			<a href="/" class="text-[var(--ink-subtle)] no-underline hover:text-[var(--ink)]">opsocket</a>
			<span>/</span>
			<a href="/legal/" class="text-[var(--ink-subtle)] no-underline hover:text-[var(--ink)]">Legal</a>
			<span>/</span>
			<span>Security Policy</span>
		</div>
		<span>Source: SECURITY.md</span>
	</div>
	<h1
		class="text-[clamp(1.85rem,3.5vw,2.5rem)] leading-[1.1] font-bold tracking-[-0.035em] text-[var(--ink)]"
	>
		Security Policy
	</h1>
	<p class="mt-3.5 max-w-[62ch] text-[1.02rem] leading-relaxed text-[var(--ink-muted)]">
		Responsible disclosure process for suspected security vulnerabilities in
		<code class="font-mono text-[0.9em]">github.com/onlyin32bit/opsocket</code>.
	</p>
</header>

<div class="doc-prose max-w-none!">
	<aside class="callout callout-status" role="note">
		<div class="callout-title">Private reporting</div>
		<div class="callout-body">
			<p>
				Please do <strong>not</strong> disclose suspected vulnerabilities in public GitHub issues or
				pull requests. Use
				<a
					href="https://github.com/onlyin32bit/opsocket/security/advisories/new"
					target="_blank"
					rel="noreferrer"
				>
					GitHub Private Vulnerability Reporting
				</a>
				so fixes can be coordinated before public disclosure.
			</p>
		</div>
	</aside>

	<h2>Reporting a vulnerability</h2>
	<p>
		Submit reports through
		<a
			href="https://github.com/onlyin32bit/opsocket/security/advisories/new"
			target="_blank"
			rel="noreferrer"
		>
			GitHub private vulnerability reporting
		</a>
		when available. If private advisories are unavailable, open a minimal issue requesting a private
		contact channel without describing the vulnerability publicly.
	</p>

	<h2>What to include</h2>
	<ul>
		<li>The affected version tag or exact Git commit SHA you tested.</li>
		<li>The security impact (for example origin bypass, auth downgrade, or denial of service).</li>
		<li>Minimal reproduction steps, test case, or wire frame sequence.</li>
	</ul>

	<aside class="callout callout-warning" role="note">
		<div class="callout-title">Sanitize captures before sharing</div>
		<div class="callout-body">
			<p>
				Remove all real credentials, session cookies, tokens, and personal data from logs, HAR files,
				or packet captures before submitting a report.
			</p>
		</div>
	</aside>

	<h2>Supported versions</h2>
	<p>
		<code>opsocket</code> is preparing its first public release series and does not yet maintain
		multiple supported release branches. Please identify the exact commit you tested when reporting an
		issue.
	</p>

	<h2>Hardening guidance</h2>
	<p>
		For application-level WebSocket security controls built into <code>opsocket</code>—including
		fail-closed upgrade authentication, default same-origin checks, <code>view=public</code>
		downgrades, and live session revocation—see
		<a href="/docs/core-concepts/authentication-and-sessions/">Authentication &amp; Sessions</a>.
	</p>
</div>
