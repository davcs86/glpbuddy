<script lang="ts">
	import { onMount } from 'svelte';
	import { enhance } from '$app/forms';
	import {
		Button,
		Field,
		FormActions,
		FormCancel,
		FormErrorSummary,
		FormFrame,
		Input,
		Page,
		PageHeader,
		RadioGroup
	} from '@hom3lab/tenant-kit-ui';
	import { summaryOf } from '../../../../lib/errors.js';
	import { UNITS } from '../../../../lib/dose.js';
	import { saved } from '../../../../lib/saved.js';

	let { data, form } = $props();

	const empty = {
		medication: '',
		strength: '',
		strengthOther: '',
		name: '',
		route: 'injection',
		unit: 'mg',
		halfLife: '',
		timeToPeak: ''
	};
	const values = $derived({ ...empty, ...(form?.values ?? {}) });
	const errors = $derived((form?.errors ?? {}) as Record<string, string>);
	const uid = $props.id();
	const summary = $derived(summaryOf(uid, errors));

	// The search narrows the list once JavaScript runs; without it every choice shows.
	let enhanced = $state(false);
	let query = $state('');
	onMount(() => (enhanced = true));
	const matches = (label: string) => label.toLowerCase().includes(query.trim().toLowerCase());
	const shown = $derived(
		data.groups
			.map((g) => ({ ...g, choices: g.choices.filter((c) => matches(c.label)) }))
			.filter((g) => g.choices.length > 0)
	);
</script>

<FormFrame documentTitle="Add medication" answer={form}>
	{#snippet chrome()}
		<PageHeader title="Add medication" back={{ href: '/medications', label: 'Medications' }} />
	{/snippet}
	<form
		method="POST"
		action="/medications/new"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={saved('Medication added')}
	>
		<FormErrorSummary errors={summary} />
		<Page.Columns>
			<Page.Main>
				{#if enhanced}
					<Field label="Search brand or generic name">
						{#snippet children(control)}
							<Input {...control} type="search" autocomplete="off" bind:value={query} />
						{/snippet}
					</Field>
				{/if}
				<RadioGroup.Root
					name="medication"
					legend="Which medication?"
					value={values.medication}
					error={errors.medication}
				>
					{#each shown as g, i (g.id)}
						<div class="grid gap-2" data-entry>
							{#each g.choices as c, j (c.value)}
								<RadioGroup.Item id={i + j === 0 ? `${uid}-medication` : undefined} value={c.value}>{c.label}</RadioGroup.Item>
							{/each}
							<div class="hidden gap-3.5 py-2" data-more>
								<RadioGroup.Root
									name="strength_{g.id}"
									legend="Strength you take now"
									value={values.medication.startsWith(`${g.id}|`) ? values.strength : ''}
								>
									{#each g.strengths as s (s.value)}
										<RadioGroup.Item value={s.value}>{s.label}</RadioGroup.Item>
									{/each}
									<RadioGroup.Item value="other">Another amount</RadioGroup.Item>
								</RadioGroup.Root>
								<Field
									id={values.medication.startsWith(`${g.id}|`) ? `${uid}-strength` : undefined}
									label="Another amount, in {g.unit}"
									error={values.medication.startsWith(`${g.id}|`) ? errors.strength : undefined}
								>
									{#snippet children(control)}
										<Input
											{...control}
											name="strength_other_{g.id}"
											inputmode="decimal"
											autocomplete="off"
											value={values.medication.startsWith(`${g.id}|`) ? values.strengthOther : ''}
										/>
									{/snippet}
								</Field>
							</div>
						</div>
					{/each}
					{#if shown.length === 0}
						<p>No medication matches.</p>
					{/if}
					<div class="grid gap-2" data-entry>
						<RadioGroup.Item value="custom">Something else</RadioGroup.Item>
						<div class="hidden gap-3.5 py-2" data-more>
							<Field id="{uid}-name" label="Name" error={errors.name}>
								{#snippet children(control)}
									<Input {...control} name="name" autocomplete="off" value={values.name} />
								{/snippet}
							</Field>
							<RadioGroup.Root name="route" legend="Taken as" value={values.route}>
								<RadioGroup.Item value="injection">Injection</RadioGroup.Item>
								<RadioGroup.Item value="oral">Pill</RadioGroup.Item>
							</RadioGroup.Root>
							<RadioGroup.Root name="unit" legend="Unit" value={values.unit}>
								{#each UNITS as u (u)}
									<RadioGroup.Item value={u}>{u}</RadioGroup.Item>
								{/each}
							</RadioGroup.Root>
						</div>
					</div>
				</RadioGroup.Root>
			</Page.Main>
			<Page.Aside>
				<!-- The optional values of a medication of your own, in view beside a list that is longer than the screen. -->
				<div class="hidden gap-3.5 xl:sticky xl:top-8" data-custom>
					<Field id="{uid}-halfLife" label="Half-life, in hours" hint="Optional" error={errors.halfLife}>
						{#snippet children(control)}
							<Input {...control} name="half_life" inputmode="decimal" autocomplete="off" value={values.halfLife} />
						{/snippet}
					</Field>
					<Field id="{uid}-timeToPeak" label="Time to peak, in hours" hint="Optional" error={errors.timeToPeak}>
						{#snippet children(control)}
							<Input {...control} name="time_to_peak" inputmode="decimal" autocomplete="off" value={values.timeToPeak} />
						{/snippet}
					</Field>
					<p class="text-muted-foreground">
						Leave these empty and everything works except the estimated level.
					</p>
				</div>
			</Page.Aside>
			<FormActions>
				<Button type="submit" size="lg">Save</Button>
				<FormCancel href="/medications" />
			</FormActions>
		</Page.Columns>
	</form>
</FormFrame>

<style>
	/* The chosen medication's strength, or the custom fields, show under it; CSS alone, so it works without JS. */
	:global([data-entry]:has(> label input[type='radio']:checked) > [data-more]) {
		display: grid;
	}
	:global(form:has(input[value='custom']:checked) [data-custom]) {
		display: grid;
	}
</style>
