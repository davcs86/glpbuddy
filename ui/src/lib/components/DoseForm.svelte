<script lang="ts">
	import { onMount, type Snippet } from 'svelte';
	import { Checkbox, Field, Fieldset, FormErrorSummary, Input, Page, RadioGroup } from '@hom3lab/tenant-kit-ui';
	import type { When } from '../dates.js';
	import { summaryOf } from '../errors.js';
	import type { SiteView } from '../dose.js';
	import BodyMap from './BodyMap.svelte';
	import NoteField from './NoteField.svelte';
	import WhenFields from './WhenFields.svelte';

	// The fields of a dose (the dose page spec), for logging one and editing one; the page draws the buttons.
	type Med = { id: string; name: string; route: string; routeWord: string; unit: string; amount: string };
	type Values = {
		medication: string;
		amount: string;
		amountFor: string;
		when: When;
		site: string;
		note: string;
		unlinked: boolean;
	};
	let {
		medications,
		lastDoses = {},
		sites,
		matches = {},
		values,
		errors = {},
		actions
	}: {
		medications: Med[];
		/** For a new dose, when the last one of each medication was. */
		lastDoses?: Record<string, string>;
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
	let amountFor = $derived(values.amountFor);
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
		amountFor = id;
		if (next?.route === 'injection' && !site) site = sites.find((s) => s.next)?.site ?? '';
	}

	const uid = $props.id();
	const summary = $derived(summaryOf(uid, errors));
</script>

<FormErrorSummary errors={summary} />
<Page.Columns>
	<Page.Main>
		{#if medications.length === 1}
			<p class="wrap-anywhere">
				<span class="font-semibold">{medications[0].name}</span> · {medications[0].routeWord}
			</p>
			<input type="hidden" name="medication" value={medications[0].id} />
		{:else}
			<RadioGroup.Root
				name="medication"
				legend="Medication"
				bind:value={medication}
				onValueChange={choose}
				error={errors.medication}
			>
				{#each medications as m, i (m.id)}
					<RadioGroup.Item
						id={i === 0 ? `${uid}-medication` : undefined}
						value={m.id}
						description="{m.routeWord} · {m.unit}">{m.name}</RadioGroup.Item
					>
				{/each}
			</RadioGroup.Root>
		{/if}
		<!-- It is of the medication chosen, which without JavaScript only a single one is sure to be. -->
		{#if lastDoses[medication] && (enhanced || medications.length === 1)}
			<p class="text-muted-foreground">{lastDoses[medication]}</p>
		{/if}
		<!-- Without JavaScript the amount does not follow the medication: the server asks when it was for another. -->
		<input type="hidden" name="amount_for" value={amountFor} />
		<input type="hidden" name="amount_drawn" value={amount} />
		<Field id="{uid}-amount" label={chosen ? `Amount (${chosen.unit})` : 'Amount'} error={errors.amount}>
			{#snippet children(control)}
				<Input {...control} name="amount" inputmode="decimal" autocomplete="off" bind:value={amount} />
			{/snippet}
		</Field>
		<WhenFields id="{uid}-when" when={values.when} error={errors.when} />
		{#if showSite}
			<BodyMap id="{uid}-site" {sites} mode="select" bind:value={site} error={errors.site} />
		{:else}
			<input type="hidden" name="site" value={site} />
		{/if}
	</Page.Main>
	<Page.Aside>
		{#if match}
			<Fieldset legend="Counts as">
				<p>{match.label}</p>
				<Checkbox name="unlinked" checked={values.unlinked}>Don’t link</Checkbox>
			</Fieldset>
		{/if}
		<NoteField id="{uid}-note" value={values.note} error={errors.note} />
	</Page.Aside>
	{@render actions()}
</Page.Columns>
