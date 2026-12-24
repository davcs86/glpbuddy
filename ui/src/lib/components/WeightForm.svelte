<script lang="ts">
	import type { Snippet } from 'svelte';
	import { FormErrorSummary } from '@hom3lab/tenant-kit-ui';
	import type { When } from '../dates.js';
	import { summaryOf } from '../errors.js';
	import type { Kept, PairFields, WeightUnitName } from '../weight.js';
	import MassFields from './MassFields.svelte';
	import NoteField from './NoteField.svelte';
	import WhenFields from './WhenFields.svelte';

	// The fields of a weight (the weight page spec's form), for adding one and editing one; the page draws the buttons.
	type Values = PairFields & { unit: WeightUnitName; when: When; note: string; kept: Kept | null };
	let {
		values,
		errors = {},
		actions
	}: { values: Values; errors?: Record<string, string>; actions: Snippet } = $props();
	const uid = $props.id();
	const summary = $derived(summaryOf(uid, errors));
</script>

<FormErrorSummary errors={summary} />
<MassFields id="{uid}-weight" name="weight" label="Weight" unit={values.unit} {values} kept={values.kept} error={errors.weight} />
<WhenFields id="{uid}-when" when={values.when} error={errors.when} />
<NoteField id="{uid}-note" value={values.note} error={errors.note} />
{@render actions()}
