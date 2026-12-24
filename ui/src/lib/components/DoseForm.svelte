<script lang="ts">
	import { onMount, type Snippet } from 'svelte';
	import { Checkbox, Field, FormErrorSummary, Input, RadioGroup, Textarea } from '@hom3lab/tenant-kit-ui';
	import type { SiteView } from '../dose.js';
	import BodyMap from './BodyMap.svelte';

	// The fields of a dose (the dose page spec), for logging one and editing one; the page draws the buttons.
	type Med = { id: string; name: string; route: string; routeWord: string; unit: string; amount: string };
	type Values = {
		medication: string;
		amount: string;
		date: string;
		time: string;
		site: string;
		note: string;
		unlinked: boolean;
	};
	let {
		medications,
		sites,
		matches = {},
		values,
		errors = {},
		actions
	}: {
		medications: Med[];
		sites: SiteView[];
		/** Per medication, the scheduled dose this one would settle, at the time the form opened with. */
		matches?: Record<string, { label: string }>;
		values: Values;
		errors?: Record<string, string>;
		actions: Snippet;
	} = $props();

	// Writable: the server renders the given values, and a choice made here overrides them until the next answer.
	let medication = $derived(values.medication);
	let amount = $derived(values.amount);
	let site = $derived(values.site);
	const chosen = $derived(medications.find((m) => m.id === medication));
	const match = $derived(matches[medication]);
	const anyInjection = $derived(medications.some((m) => m.route === 'injection'));
	// Until JavaScript runs the site shows whenever an injection is offered, and the server drops a site posted
	// for a pill; once it runs, the site follows the medication chosen.
	let enhanced = $state(false);
	onMount(() => (enhanced = true));
	const showSite = $derived(enhanced ? chosen?.route === 'injection' : anyInjection);

	function choose(id: string) {
		const next = medications.find((m) => m.id === id);
		amount = next?.amount ?? '';
		if (next?.route === 'injection' && !site) site = sites.find((s) => s.next)?.site ?? '';
	}

	const summary = $derived(Object.values(errors).map((message) => ({ message })));
</script>

<FormErrorSummary errors={summary} title="Check the fields with a message." />
{#if medications.length === 1}
	<p class="wrap-anywhere"><span class="font-semibold">{medications[0].name}</span> · {medications[0].routeWord}</p>
	<input type="hidden" name="medication" value={medications[0].id} />
{:else}
	<RadioGroup.Root
		name="medication"
		legend="Medication"
		bind:value={medication}
		onValueChange={choose}
	>
		{#each medications as m (m.id)}
			<RadioGroup.Item value={m.id} description="{m.routeWord} · {m.unit}">{m.name}</RadioGroup.Item>
		{/each}
	</RadioGroup.Root>
	{#if errors.medication}
		<p class="text-(length:--font-size-secondary-sm) font-semibold text-destructive">{errors.medication}</p>
	{/if}
{/if}
<Field label="Amount" hint={chosen ? `In ${chosen.unit}` : undefined} error={errors.amount}>
	{#snippet children(control)}
		<Input {...control} name="amount" inputmode="decimal" autocomplete="off" bind:value={amount} />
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
{#if showSite}
	<BodyMap {sites} mode="select" bind:value={site} error={errors.site} />
{:else}
	<input type="hidden" name="site" value={site} />
{/if}
{#if match}
	<div class="flex flex-col gap-1">
		<p class="text-(length:--font-size-secondary-sm) text-muted-foreground">Counts as</p>
		<p>{match.label}</p>
		<Checkbox name="unlinked" checked={values.unlinked}>Don’t link</Checkbox>
	</div>
{/if}
<Field label="Note" hint="Optional" error={errors.note}>
	{#snippet children(control)}
		<Textarea {...control} name="note" value={values.note} />
	{/snippet}
</Field>
{@render actions()}
