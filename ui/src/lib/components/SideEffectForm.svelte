<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Checkbox, Field, FormErrorSummary, Input, RadioGroup, Textarea } from '@hom3lab/tenant-kit-ui';
	import { EFFECTS, SEVERITIES } from '../sideEffects.js';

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
	const summary = $derived(Object.values(errors).map((message) => ({ message })));
</script>

<FormErrorSummary errors={summary} title="Check the fields with a message." />
{#if mode === 'log'}
	<fieldset class="grid min-w-0 gap-1" aria-describedby={errors.effect ? 'effect-error' : undefined}>
		<legend class="mb-2 text-(length:--font-size-secondary-sm) text-muted-foreground">What did you feel?</legend>
		<div class="grid grid-cols-[repeat(auto-fill,minmax(min(14rem,100%),1fr))] gap-x-3">
			{#each EFFECTS as e (e.id)}
				<Checkbox name="effect" value={e.id} checked={values.effects.includes(e.id)}>{e.label}</Checkbox>
			{/each}
			{#each own as n (n.id)}
				<Checkbox name="effect" value="type:{n.id}" checked={values.effects.includes(`type:${n.id}`)}>
					{n.name}
				</Checkbox>
			{/each}
		</div>
		{#if errors.effect}
			<p id="effect-error" class="text-(length:--font-size-secondary-sm) font-semibold text-destructive">
				{errors.effect}
			</p>
		{/if}
		<a href="/side-effects/names" class="flex min-h-11 items-center underline">Edit your own names</a>
	</fieldset>
{:else}
	<Field label="What did you feel?" error={errors.effect}>
		{#snippet children(control)}
			<select
				{...control}
				name="effect"
				class="h-(--control-height) w-full min-w-0 rounded-(--radius-input) border border-input bg-background px-3 text-(length:--font-size-input) text-foreground shadow-xs focus-visible:border-primary focus-visible:ring-3 focus-visible:ring-primary/32 focus-visible:outline-none aria-invalid:border-destructive"
			>
				{#each EFFECTS as e (e.id)}
					<option value={e.id} selected={values.effects.includes(e.id)}>{e.label}</option>
				{/each}
				{#each own as n (n.id)}
					<option value="type:{n.id}" selected={values.effects.includes(`type:${n.id}`)}>{n.name}</option>
				{/each}
			</select>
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
