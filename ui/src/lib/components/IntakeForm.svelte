<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Field, FormErrorSummary, Input, Textarea } from '@hom3lab/tenant-kit-ui';
	import { INTAKE_SENTENCE, type IntakeKind, type WaterUnitName } from '../intake.js';
	import type { Kept } from '../weight.js';
	import KeptFields from './KeptFields.svelte';

	// The fields of an intake (the intake page spec's form), for adding one and editing one; the page draws the buttons.
	type Values = { amount: string; date: string; time: string; note: string; kept: Kept | null };
	let {
		kind,
		unit,
		values,
		errors = {},
		actions
	}: { kind: IntakeKind; unit: WaterUnitName; values: Values; errors?: Record<string, string>; actions: Snippet } =
		$props();
	const summary = $derived(Object.values(errors).map((message) => ({ message })));
	const label = $derived(
		kind === 'protein' ? 'Protein (g)' : kind === 'calories' ? 'Calories (kcal)' : unit === 'ml' ? 'Water (ml)' : 'Water (US fl oz)'
	);
</script>

<p>{INTAKE_SENTENCE}</p>
<FormErrorSummary errors={summary} title="Check the fields with a message." />
{#if kind === 'water'}
	<input type="hidden" name="amount_shown" value={unit} />
	<KeptFields name="amount" kept={values.kept} />
{/if}
<Field {label} error={errors.amount}>
	{#snippet children(control)}
		<Input
			{...control}
			name="amount"
			inputmode={kind === 'water' && unit === 'floz' ? 'decimal' : 'numeric'}
			autocomplete="off"
			value={values.amount}
		/>
	{/snippet}
</Field>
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
