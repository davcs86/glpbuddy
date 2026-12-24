<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Checkbox, Field, Fieldset, FormErrorSummary, NativeSelect, RadioGroup } from '@hom3lab/tenant-kit-ui';
	import { summaryOf } from '../errors.js';
	import { EFFECTS, SEVERITIES } from '../sideEffects.js';
	import NoteField from './NoteField.svelte';
	import WhenFields from './WhenFields.svelte';

	// The fields of a side effect (the side effects page spec), for logging several at once and editing one; the page
	// draws the buttons.
	type Values = { effects: string[]; severity: string; date: string; time: string; note: string };
	let {
		mode,
		own,
		values,
		errors = {},
		actions
	}: {
		mode: 'log' | 'edit';
		own: { id: string; name: string }[];
		values: Values;
		errors?: Record<string, string>;
		actions: Snippet;
	} = $props();
	// The form's value for no severity; the server reads any value that is not a severity as none.
	const NO_SEVERITY = 'none';
	const uid = $props.id();
	const summary = $derived(summaryOf(uid, errors));
</script>

<FormErrorSummary errors={summary} />
{#if mode === 'log'}
	<Fieldset legend="What did you feel?" error={errors.effect}>
		<div class="grid grid-cols-[repeat(auto-fill,minmax(min(14rem,100%),1fr))] gap-x-3">
			{#each EFFECTS as e, i (e.id)}
				<Checkbox
					id={i === 0 ? `${uid}-effect` : undefined}
					name="effect"
					value={e.id}
					checked={values.effects.includes(e.id)}>{e.label}</Checkbox
				>
			{/each}
			{#each own as n (n.id)}
				<Checkbox name="effect" value="type:{n.id}" checked={values.effects.includes(`type:${n.id}`)}>
					{n.name}
				</Checkbox>
			{/each}
		</div>
		<a href="/side-effects/names" class="flex min-h-11 items-center underline">Edit your own names</a>
	</Fieldset>
{:else}
	<Field id="{uid}-effect" label="What did you feel?" error={errors.effect}>
		{#snippet children(control)}
			<NativeSelect {...control} name="effect" value={values.effects[0]}>
				{#each EFFECTS as e (e.id)}
					<option value={e.id}>{e.label}</option>
				{/each}
				{#each own as n (n.id)}
					<option value="type:{n.id}">{n.name}</option>
				{/each}
			</NativeSelect>
		{/snippet}
	</Field>
{/if}
<RadioGroup.Root
	name="severity"
	legend="How strong?"
	value={values.severity || NO_SEVERITY}
	aria-describedby="severity-hint"
>
	<p id="severity-hint" class="text-(length:--font-size-meta) text-muted-foreground">Optional</p>
	{#each SEVERITIES as s (s.value)}
		<RadioGroup.Item value={s.value}>{s.label}</RadioGroup.Item>
	{/each}
	<RadioGroup.Item value={NO_SEVERITY}>Not sure</RadioGroup.Item>
</RadioGroup.Root>
<WhenFields id="{uid}-when" date={values.date} time={values.time} error={errors.when} />
<NoteField id="{uid}-note" value={values.note} error={errors.note} />
{@render actions()}
