<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Field, FormErrorSummary, Input, Textarea } from '@hom3lab/tenant-kit-ui';
	import type { Kept, PairFields, WeightUnitName } from '../weight.js';
	import MassFields from './MassFields.svelte';

	// The fields of a weight (the weight page spec's form), for adding one and editing one; the page draws the buttons.
	type Values = PairFields & { date: string; time: string; note: string; kept: Kept | null };
	let {
		unit,
		values,
		errors = {},
		actions
	}: { unit: WeightUnitName; values: Values; errors?: Record<string, string>; actions: Snippet } = $props();
	const summary = $derived(Object.values(errors).map((message) => ({ message })));
</script>

<FormErrorSummary errors={summary} title="Check the fields with a message." />
<MassFields name="weight" label="Weight" {unit} {values} kept={values.kept} error={errors.weight} />
<fieldset class="grid min-w-0 gap-3.5">
	<legend class="mb-2 text-(length:--font-size-secondary-sm) text-muted-foreground">When</legend>
	<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
		<Field label="Date" error={errors.when}>
			{#snippet children(control)}
				<Input {...control} type="date" name="date" value={values.date} />
			{/snippet}
		</Field>
		<Field label="Time">
			{#snippet children(control)}
				<Input {...control} type="time" name="time" value={values.time} />
			{/snippet}
		</Field>
	</div>
</fieldset>
<Field label="Note" hint="Optional" error={errors.note}>
	{#snippet children(control)}
		<Textarea {...control} name="note" value={values.note} />
	{/snippet}
</Field>
{@render actions()}
