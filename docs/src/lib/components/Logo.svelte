<script lang="ts">
	interface Props {
		size?: number;
		class?: string;
		mono?: boolean;
	}

	let { size = 24, class: className = '', mono = false }: Props = $props();
	const uid = $props.id();
	const maskId = `opsocket-duplex-mask-${uid}`;
</script>

<svg
	width={size}
	height={size}
	viewBox="0 0 64 64"
	fill="none"
	xmlns="http://www.w3.org/2000/svg"
	aria-hidden="true"
	class={className}
>
	<defs>
		<mask id={maskId} maskUnits="userSpaceOnUse" x="0" y="0" width="64" height="64">
			<rect width="64" height="64" fill="white" />
			<path
				d="M 27 39 C 30 35, 34 29, 37 25"
				stroke="black"
				stroke-width="11.6"
				stroke-linecap="round"
			/>
		</mask>
	</defs>
	<g transform="rotate(14 32 32)">
		<!-- Back ribbon: outgoing request -->
		<path
			d="M 10 32 C 10 18, 25 18, 32 32 C 39 46, 54 46, 54 32"
			stroke={mono ? 'currentColor' : '#2563EB'}
			stroke-width="7.4"
			stroke-linecap="round"
			mask={`url(#${maskId})`}
		/>
		<!-- Front ribbon: returning response -->
		<path
			d="M 54 32 C 54 18, 39 18, 32 32 C 25 46, 10 46, 10 32"
			stroke={mono ? 'currentColor' : '#60A5FA'}
			stroke-opacity={mono ? '0.52' : '1'}
			stroke-width="7.4"
			stroke-linecap="round"
		/>
	</g>
</svg>
