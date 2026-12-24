<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import { Field, Input } from '@hom3lab/tenant-kit-ui';

	// A number with its unit beside it, as the dose and schedule page specs draw it: "[ 0.5 ] mg".
	let {
		id,
		label,
		unit,
		error,
		value = $bindable(),
		...rest
	}: Omit<ComponentProps<typeof Input>, 'id' | 'value'> & {
		id: string;
		label: string;
		unit?: string;
		error?: string;
		value?: string;
	} = $props();
</script>

<Field {id} {label} {error}>
	{#snippet children(control)}
		<div class="flex items-center gap-2">
			<Input
				{...control}
				aria-describedby={[unit && `${id}-unit`, control['aria-describedby']].filter(Boolean).join(' ') || undefined}
				autocomplete="off"
				bind:value
				{...rest}
			/>
			{#if unit}<span id="{id}-unit" class="shrink-0">{unit}</span>{/if}
		</div>
	{/snippet}
</Field>
