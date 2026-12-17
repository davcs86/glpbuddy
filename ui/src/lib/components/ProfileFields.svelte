<script lang="ts">
	import { onMount } from 'svelte';
	import { Field, Input, RadioGroup } from '@hom3lab/tenant-kit-ui';
	import { HEIGHT_UNITS, WATER_UNITS, WEIGHT_UNITS } from '../glp.js';

	type Values = {
		displayName: string;
		timeZone: string;
		weightUnit: string;
		heightUnit: string;
		waterUnit: string;
	};
	let {
		values,
		errors = {},
		zones,
		guessZone = false
	}: { values: Values; errors?: Record<string, string>; zones: string[]; guessZone?: boolean } = $props();

	// svelte-ignore state_referenced_locally
	let zone = $state(values.timeZone);
	$effect.pre(() => {
		zone = values.timeZone;
	});
	// Without JavaScript the list starts at the stored zone, or unselected.
	onMount(() => {
		if (!guessZone || zone) return;
		const guess = Intl.DateTimeFormat().resolvedOptions().timeZone;
		if (zones.includes(guess)) zone = guess;
	});
</script>

<Field
	label="Display name"
	hint="Shown to you and printed on your PDF. Administrators do not see it."
	error={errors.displayName}
>
	{#snippet children(control)}
		<Input {...control} name="display_name" autocomplete="name" required value={values.displayName} />
	{/snippet}
</Field>
<Field
	label="Time zone"
	hint="Due times and days follow this zone. You can change it later in Profile."
	error={errors.timeZone}
>
	{#snippet children(control)}
		<select {...control} name="time_zone" class="h-(--control-height) w-full min-w-0 rounded-(--radius-input) border border-input bg-background px-3 text-(length:--font-size-input) text-foreground shadow-xs focus-visible:border-primary focus-visible:ring-3 focus-visible:ring-primary/32 focus-visible:outline-none aria-invalid:border-destructive" required bind:value={zone}>
			<option value="" disabled>Choose your time zone</option>
			{#each zones as z (z)}
				<option value={z}>{z.replaceAll('_', ' ')}</option>
			{/each}
		</select>
	{/snippet}
</Field>
<RadioGroup.Root name="weight_unit" legend="Weight" value={values.weightUnit || 'kg'}>
	{#each WEIGHT_UNITS as u (u.value)}
		<RadioGroup.Item value={u.value}>{u.label}</RadioGroup.Item>
	{/each}
</RadioGroup.Root>
<RadioGroup.Root name="height_unit" legend="Height" value={values.heightUnit || 'cm'}>
	{#each HEIGHT_UNITS as u (u.value)}
		<RadioGroup.Item value={u.value}>{u.label}</RadioGroup.Item>
	{/each}
</RadioGroup.Root>
<RadioGroup.Root name="water_unit" legend="Water" value={values.waterUnit || 'ml'}>
	{#each WATER_UNITS as u (u.value)}
		<RadioGroup.Item value={u.value}>{u.label}</RadioGroup.Item>
	{/each}
</RadioGroup.Root>
