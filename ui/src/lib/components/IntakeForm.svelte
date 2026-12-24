<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Field, FormErrorSummary, Input } from '@hom3lab/tenant-kit-ui';
	import type { When } from '../dates.js';
	import { summaryOf } from '../errors.js';
	import { INTAKE_SENTENCE, type IntakeKind, type WaterUnitName } from '../intake.js';
	import type { Kept } from '../weight.js';
	import KeptFields from './KeptFields.svelte';
	import NoteField from './NoteField.svelte';
	import WhenFields from './WhenFields.svelte';

	// The fields of an intake (the intake page spec's form), for adding one and editing one; the page draws the buttons.
	type Values = { amount: string; unit: WaterUnitName; when: When; note: string; kept: Kept | null };
	let {
		kind,
		values,
		errors = {},
		actions
	}: { kind: IntakeKind; values: Values; errors?: Record<string, string>; actions: Snippet } = $props();
	const unit = $derived(values.unit);
	const uid = $props.id();
	const summary = $derived(summaryOf(uid, errors));
	const label = $derived(
		kind === 'protein' ? 'Amount (g)' : kind === 'calories' ? 'Amount (kcal)' : unit === 'ml' ? 'Amount (ml)' : 'Amount (US fl oz)'
	);
</script>

<p>{INTAKE_SENTENCE}</p>
<FormErrorSummary errors={summary} />
{#if kind === 'water'}
	<input type="hidden" name="amount_shown" value={unit} />
	<KeptFields name="amount" kept={values.kept} />
{/if}
<Field id="{uid}-amount" {label} error={errors.amount}>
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
<WhenFields id="{uid}-when" when={values.when} error={errors.when} />
<NoteField id="{uid}-note" value={values.note} error={errors.note} />
{@render actions()}
