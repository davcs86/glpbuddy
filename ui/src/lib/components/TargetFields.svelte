<script lang="ts">
	import { Field, Input } from '@hom3lab/tenant-kit-ui';
	import type { WaterUnitName } from '../intake.js';
	import type { Kept } from '../weight.js';
	import KeptFields from './KeptFields.svelte';

	// The profile's Daily targets group (the profile page spec): each optional. The water field names the unit it was
	// drawn in, so a unit switched in the same save does not misread it.
	type Targets = { protein: string; calories: string; water: string; waterShown: WaterUnitName; waterKept: Kept | null };
	let { uid, targets, errors = {} }: { uid: string; targets: Targets; errors?: Record<string, string> } = $props();
	const hint = 'Optional';
</script>

<fieldset class="grid min-w-0 gap-3.5">
	<legend class="mb-2 font-heading">Daily targets</legend>
	<Field id="{uid}-proteinTarget" label="Protein (g)" {hint} error={errors.proteinTarget}>
		{#snippet children(control)}
			<Input {...control} name="protein_target" inputmode="numeric" autocomplete="off" value={targets.protein} />
		{/snippet}
	</Field>
	<Field id="{uid}-caloriesTarget" label="Calories (kcal)" {hint} error={errors.caloriesTarget}>
		{#snippet children(control)}
			<Input {...control} name="calories_target" inputmode="numeric" autocomplete="off" value={targets.calories} />
		{/snippet}
	</Field>
	<input type="hidden" name="water_target_shown" value={targets.waterShown} />
	<KeptFields name="water_target" kept={targets.waterKept} />
	<!-- Another unit is another field, or the kit would put a number typed in the old one back into it. -->
	{#key targets.waterShown}
		<Field
			id="{uid}-waterTarget"
			label={targets.waterShown === 'ml' ? 'Water (ml)' : 'Water (US fl oz)'}
			{hint}
			error={errors.waterTarget}
		>
			{#snippet children(control)}
				<Input
					{...control}
					name="water_target"
					inputmode={targets.waterShown === 'ml' ? 'numeric' : 'decimal'}
					autocomplete="off"
					value={targets.water}
				/>
			{/snippet}
		</Field>
	{/key}
</fieldset>
