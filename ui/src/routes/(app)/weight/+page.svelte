<script lang="ts">
	import { Button, Card, cn, Collapsible, Field, NativeSelect, PageHeader, Table } from '@hom3lab/tenant-kit-ui';
	import { enhance } from '$app/forms';
	import EntryList from '../../../lib/components/EntryList.svelte';
	import EntryRow from '../../../lib/components/EntryRow.svelte';
	import FilterForm from '../../../lib/components/FilterForm.svelte';
	import SaveAlert from '../../../lib/components/SaveAlert.svelte';
	import WeightChart from '../../../lib/components/WeightChart.svelte';
	import ZoneLine from '../../../lib/components/ZoneLine.svelte';
	import { savedOnPage, type Told } from '../../../lib/saved.js';
	import { appName } from '../../../lib/app.js';

	let { data } = $props();
	let told = $state.raw<Told>();
</script>

<svelte:head><title>Weight · {appName}</title></svelte:head>

<div class="flex flex-col gap-4.5 xl:mx-auto xl:w-230">
	<PageHeader class="mb-0" title="Weight">
		{#snippet actions()}
			{#if data.ever}
				<Button href="/weight/new" data-drawer="Add weight">Add weight</Button>
			{/if}
		{/snippet}
	</PageHeader>
	{#if !data.ever}
		<Card.Root class="max-w-180 border-dashed">
			<Card.Content class="flex flex-col gap-2">
				<p>No weight yet</p>
				<Button href="/weight/new" data-drawer="Add weight">Add weight</Button>
			</Card.Content>
		</Card.Root>
	{:else}
		<div class="grid max-w-180 grid-cols-1 gap-4.5 xl:max-w-none xl:grid-cols-2 xl:gap-x-6">
			<div class="flex min-w-0 flex-col gap-3.5">
				{#if data.offer}
					<Card.Root>
						<Card.Content class="flex flex-col gap-3">
							<p>Your trend has reached your goal weight. You can switch the chart to a maintenance band.</p>
							<div class="flex flex-wrap gap-2">
								<Button
									href="/profile/maintenance"
									variant="outline"
									data-drawer="Turn on maintenance">Set up maintenance</Button
								>
								<form method="POST" action={data.dismiss} use:enhance={savedOnPage({ tell: (t) => (told = t), again: true })}>
									<Button type="submit" variant="ghost">Not now</Button>
								</form>
							</div>
							<SaveAlert {told} />
						</Card.Content>
					</Card.Root>
				{/if}
				<nav aria-label="Range" class="flex flex-wrap gap-1 rounded-(--radius-control) bg-muted p-1">
					{#each data.ranges as r (r.value)}
						<a
							href={r.href}
							aria-current={data.range === r.value ? 'page' : undefined}
							class={cn(
								'flex min-h-11 min-w-11 flex-auto items-center justify-center rounded-(--radius-input) px-1 text-sm font-semibold whitespace-nowrap text-muted-foreground',
								data.range === r.value && 'bg-card text-foreground shadow-xs'
							)}
						>
							{r.label}
						</a>
					{/each}
				</nav>
				{#if data.medications.length > 1}
					<FilterForm>
						<input type="hidden" name="range" value={data.range} />
						<Field label="Colour by dose of">
							{#snippet children(control)}
								<NativeSelect {...control} name="medication" value={data.medicationId}>
									{#each data.medications as m (m.id)}
										<option value={m.id}>{m.name}</option>
									{/each}
								</NativeSelect>
							{/snippet}
						</Field>
					</FilterForm>
				{/if}
				<Card.Root>
					<Card.Content class="@container flex flex-col gap-3">
						{#if data.days.length === 0}
							<p>No weights in this range.</p>
						{:else if data.days.length === 1}
							<p>Only one weight in this range, so there is no line to draw.</p>
						{:else}
							<WeightChart {...data.chart} unit={data.unit} describedby="weight-summary" />
						{/if}
					</Card.Content>
				</Card.Root>
				{#if data.change || data.maintenance || data.goal || data.bmi}
					<dl id="weight-summary" class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1">
						{#if data.change}
							<dt class="text-muted-foreground">In this range</dt>
							<dd>{data.change}</dd>
						{/if}
						{#if data.maintenance}
							<dt class="text-muted-foreground">Maintenance</dt>
							<dd>{data.maintenance}</dd>
						{/if}
						{#if data.goal}
							<dt class="text-muted-foreground">Goal</dt>
							<dd>{data.goal}</dd>
						{/if}
						{#if data.bmi}
							<dt class="text-muted-foreground">BMI</dt>
							<dd>{data.bmi}</dd>
						{/if}
					</dl>
				{/if}
				{#if data.days.length > 1}
					<Collapsible.Root>
						<Collapsible.Trigger>Chart data</Collapsible.Trigger>
						<Collapsible.Content>
							<Table.Root label="Chart data" class="[&_td]:px-1.5 [&_td]:whitespace-nowrap [&_th]:px-1.5 [&_thead_th]:py-2 [&_thead_th]:align-bottom [&_thead_th]:whitespace-normal">
								<Table.Header>
									<Table.Row>
										<Table.Head>Date</Table.Head>
										<Table.Head>Weight{data.tableUnit && `, ${data.tableUnit}`}</Table.Head>
										<Table.Head>7-day trend{data.tableUnit && `, ${data.tableUnit}`}</Table.Head>
										<Table.Head>Dose in effect</Table.Head>
									</Table.Row>
								</Table.Header>
								<Table.Body>
									{#each data.days as d (d.date)}
										<Table.Row>
											<Table.Head scope="row">{d.label}</Table.Head>
											<Table.Cell>{d.weight}</Table.Cell>
											<Table.Cell>{d.trend}</Table.Cell>
											<Table.Cell>{d.dose || '—'}</Table.Cell>
										</Table.Row>
									{/each}
								</Table.Body>
							</Table.Root>
						</Collapsible.Content>
					</Collapsible.Root>
				{/if}
			</div>
			<div class="flex min-w-0 flex-col gap-2">
				<Card.Root>
					<Card.Header><Card.Title level={2}>Entries</Card.Title></Card.Header>
					<Card.Content class="flex flex-col gap-2">
						{#if data.entries.length === 0}
							<p>No weights in this range.</p>
						{/if}
						<EntryList>
							{#each data.entries as w (w.id)}
								<EntryRow href="/weight/{w.id}" title="Edit weight" time={w.when} text={w.value} />
							{/each}
						</EntryList>
						{#if data.entries.length > 0}<ZoneLine zone={data.zone} />{/if}
						{#if data.older}
							<Button href={data.older} variant="ghost">Older</Button>
						{/if}
					</Card.Content>
				</Card.Root>
			</div>
		</div>
	{/if}
</div>
