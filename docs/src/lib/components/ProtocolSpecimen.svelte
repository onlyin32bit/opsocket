<script lang="ts">
	interface OpcodeSpec {
		code: number;
		label: string;
		flow: 'outbound' | 'inbound' | 'duplex' | 'reserved';
		wireJson: string;
	}

	const OPCODES: OpcodeSpec[] = [
		{
			code: 3,
			label: 'Request',
			flow: 'outbound',
			wireJson: `{
  "o": 3,
  "d": {
    "requestId": "r1",
    "requestType": "Board.Increment",
    "requestData": { "amount": 5 }
  }
}`
		},
		{
			code: 4,
			label: 'Response',
			flow: 'inbound',
			wireJson: `{
  "o": 4,
  "d": {
    "requestId": "r1",
    "requestType": "Board.Increment",
    "requestStatus": { "ok": true },
    "responseData": { "total": 5 }
  }
}`
		},
		{
			code: 2,
			label: 'Event',
			flow: 'inbound',
			wireJson: `{
  "o": 2,
  "d": {
    "eventType": "board.updated",
    "eventData": { "total": 5 }
  }
}`
		},
		{
			code: 0,
			label: 'Greeting',
			flow: 'inbound',
			wireJson: `{
  "o": 0,
  "d": {
    "protocol_version": 1,
    "client_id": "c1",
    "server_time": 1700000000000,
    "authenticated": true,
    "subject": "usr_42",
    "roles": ["editor"]
  }
}`
		},
		{
			code: 1,
			label: 'Auth',
			flow: 'reserved',
			wireJson: `{
  "o": 1,
  "d": {
    "requestId": "reserved",
    "requestType": "ignored"
  }
}`
		},
		{
			code: 5,
			label: 'Heartbeat',
			flow: 'duplex',
			wireJson: `{
  "o": 5,
  "d": {
    "client_time": 1700000000010,
    "server_time": 1700000000024
  }
}`
		}
	];

	const DIRECTIONS = {
		outbound: 'Client to server',
		inbound: 'Server to client',
		duplex: 'Both directions',
		reserved: 'Reserved. Authentication happens during the HTTP upgrade.'
	} as const;

	const group = $props.id();
	let activeCode = $state(OPCODES[0].code);
	const current = $derived(OPCODES.find((op) => op.code === activeCode) ?? OPCODES[0]);
	const lines = $derived(current.wireJson.split('\n'));
	const envelopeField = /^\s*"[od]":/;
</script>

<section data-ui class="min-w-0" aria-labelledby="wire-inspector">
	<header class="mb-2 flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
		<h2 id="wire-inspector" class="text-2xl font-semibold tracking-tight">Example frame</h2>
		<p class="text-base text-[var(--ink-muted)]" aria-live="polite">{DIRECTIONS[current.flow]}</p>
	</header>

	<div class="rounded-md bg-[color-mix(in_srgb,var(--surface)_78%,var(--accent-soft))]">
		<fieldset class="grid min-w-0 grid-cols-3 gap-x-2 gap-y-0.5 px-3 py-1 sm:flex sm:flex-wrap sm:gap-x-1.5 xl:gap-x-4 xl:px-5">
			<legend class="sr-only">Frame type</legend>
			{#each OPCODES as op (op.code)}
				<label class="relative min-w-11 cursor-pointer">
					<input class="peer sr-only" type="radio" name={group} value={op.code} bind:group={activeCode} />
					<span class="flex min-h-11 items-center px-0.5 text-base font-medium text-[var(--ink-muted)] underline-offset-[0.4em] hover:text-[var(--ink)] peer-checked:text-[var(--accent)] peer-checked:underline peer-checked:decoration-2 peer-focus-visible:rounded-sm peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-[var(--accent)]">
						{op.label}
					</span>
				</label>
			{/each}
		</fieldset>

		<pre class="m-0 rounded-b-md bg-[color-mix(in_srgb,var(--surface-elevated)_48%,transparent)] px-3 py-4 text-base leading-[1.5] whitespace-pre-wrap wrap-anywhere sm:px-5 sm:py-5"><code>{#each lines as line, index}<span class="inline-block w-full ps-[5ch] -indent-[5ch] align-top {envelopeField.test(line) ? 'text-[var(--accent)]' : ''}">{line}</span>{index < lines.length - 1 ? '\n' : ''}{/each}</code></pre>
	</div>
</section>
