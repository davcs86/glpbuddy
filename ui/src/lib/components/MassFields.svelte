<script lang="ts">
	import { Field, Input } from '@hom3lab/tenant-kit-ui';
	import type { Kept, PairFields, WeightUnitName } from '../weight.js';
	import KeptFields from './KeptFields.svelte';

	// A weight's fields in the person's unit: one ("Weight (kg)"), or stones and pounds side by side. The hidden field
	// names the unit they were drawn in, so a unit changed in the same save does not misread them.
	let {
		id,
		name,
		label,
		unit,
		values,
		error,
		hint,
		kept = null
	}: {
		/** The id of the field that carries the error. */
		id?: string;
		name: string;
		label: string;
		unit: WeightUnitName;
		values: PairFields;
		error?: string;
		hint?: string;
		kept?: Kept | null;
	} = $props();
</script>

<input type="hidden" name="{name}_shown" value={unit} />
<KeptFields {name} {kept} />
{#if unit === 'st_lb'}
	<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
		<Field {id} label="{label} (st)" {hint} {error}>
			{#snippet children(control)}
				<Input {...control} name="{name}_st" inputmode="numeric" autocomplete="off" value={values.main} />
			{/snippet}
		</Field>
		<Field label="{label} (lb)">
			{#snippet children(control)}
				<Input {...control} name="{name}_lb" inputmode="decimal" autocomplete="off" value={values.minor} />
			{/snippet}
		</Field>
	</div>
{:else}
	<!-- Another unit is another field, or the kit would put a number typed in the old one back into it. -->
	{#key unit}
		<Field {id} label="{label} ({unit})" {hint} {error}>
			{#snippet children(control)}
				<Input {...control} {name} inputmode="decimal" autocomplete="off" value={values.main} />
			{/snippet}
		</Field>
	{/key}
{/if}
