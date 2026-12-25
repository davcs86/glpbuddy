<script lang="ts">
	import { Field, Input } from '@hom3lab/tenant-kit-ui';
	import type { HeightUnitName, Kept, PairFields, WeightUnitName } from '../weight.js';
	import KeptFields from './KeptFields.svelte';
	import MassFields from './MassFields.svelte';

	// The profile's Body group (the profile page spec): a height, used only for BMI, and a goal weight, both optional.
	let {
		uid,
		heightUnit,
		weightUnit,
		height,
		goal,
		heightKept = null,
		goalKept = null,
		errors = {}
	}: {
		uid: string;
		heightUnit: HeightUnitName;
		weightUnit: WeightUnitName;
		height: PairFields;
		goal: PairFields;
		heightKept?: Kept | null;
		goalKept?: Kept | null;
		errors?: Record<string, string>;
	} = $props();
	const hint = 'Optional; used only to show BMI.';
</script>

<fieldset class="grid min-w-0 gap-3.5">
	<legend class="mb-2 font-heading">Body</legend>
	<input type="hidden" name="height_shown" value={heightUnit} />
	<KeptFields name="height" kept={heightKept} />
	{#if heightUnit === 'ft_in'}
		<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
			<Field id="{uid}-height" label="Height (ft)" {hint} error={errors.height}>
				{#snippet children(control)}
					<Input {...control} name="height_ft" inputmode="numeric" autocomplete="off" value={height.main} />
				{/snippet}
			</Field>
			<Field label="Height (in)">
				{#snippet children(control)}
					<Input {...control} name="height_in" inputmode="decimal" autocomplete="off" value={height.minor} />
				{/snippet}
			</Field>
		</div>
	{:else}
		<Field id="{uid}-height" label="Height (cm)" {hint} error={errors.height}>
			{#snippet children(control)}
				<Input {...control} name="height" inputmode="decimal" autocomplete="off" value={height.main} />
			{/snippet}
		</Field>
	{/if}
	<MassFields
		id="{uid}-goal"
		name="goal"
		label="Goal weight"
		unit={weightUnit}
		values={goal}
		kept={goalKept}
		error={errors.goal}
		hint="Optional"
	/>
</fieldset>
