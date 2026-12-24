<script lang="ts">
	import { Button, Card, Checkbox, cn, Collapsible, PageHeader, Table } from '@hom3lab/tenant-kit-ui';
	import FilterForm from '../../../lib/components/FilterForm.svelte';
	import LevelChart from '../../../lib/components/LevelChart.svelte';
	import NumberedLine from '../../../lib/components/NumberedLine.svelte';
	import { appName } from '../../../lib/app.js';

	let { data } = $props();
	const curves = $derived(data.level?.curves ?? []);
	const planned = $derived(
		curves
			.flatMap((c) => c.planned.map((p) => ({ key: `${c.key}:${p.at}`, number: c.number, ...p })))
			.sort((a, b) => a.at - b.at)
	);
	const drawn = $derived(curves.some((c) => c.highest > 0));
	// A single point draws an invisible line, so it is a sentence instead (COMPONENTS §12).
	const points = $derived(Math.max(0, ...curves.map((c) => c.points.length)));
</script>

<svelte:head><title>Estimated level · {appName}</title></svelte:head>

<div class="flex flex-col gap-4.5 xl:mx-auto xl:w-230">
	<PageHeader class="mb-0" title="Estimated level" />
	{#if data.level}
		<p class="max-w-180 text-muted-foreground">{data.level.disclaimer}</p>
		{#if data.level.customDisclaimer}
			<p class="max-w-180 text-muted-foreground">{data.level.customDisclaimer}</p>
		{/if}
	{/if}
	{#if data.withoutValues.length > 0}
		<Card.Root class="max-w-180 border-dashed">
			<Card.Content class="flex flex-col gap-2">
				{#each data.withoutValues as m (m.id)}
					<div class="flex flex-wrap items-center justify-between gap-2">
						<p class="wrap-anywhere">{m.name}: add a half-life and a time to peak to see an estimate</p>
						<Button
							href="/medications/{m.id}"
							variant="outline"
							class="h-auto min-h-11 max-w-full whitespace-normal wrap-anywhere"
							data-drawer="Edit medication">Edit {m.name}</Button
						>
					</div>
				{/each}
			</Card.Content>
		</Card.Root>
	{/if}
	{#if curves.length === 0}
		<Card.Root class="max-w-180 border-dashed">
			<Card.Content class="flex flex-col gap-2">
				<p>No doses yet, so there is nothing to estimate.</p>
				{#if data.hasMedication}
					<Button href="/doses/new">Log dose</Button>
				{:else}
					<Button href="/medications/new">Add your medication</Button>
				{/if}
			</Card.Content>
		</Card.Root>
	{:else}
		<div class="grid max-w-180 grid-cols-1 gap-4.5 xl:max-w-none xl:grid-cols-2 xl:gap-x-6">
			<div class="flex min-w-0 flex-col gap-3.5">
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
				<FilterForm>
					<input type="hidden" name="range" value={data.range} />
					<Checkbox name="effects" value="1" checked={data.effects}>Show side effects</Checkbox>
				</FilterForm>
				<Card.Root>
					<Card.Content class="@container flex flex-col gap-3">
						{#if drawn && points > 1 && data.level}
							<LevelChart
								zone={data.level.zone}
								from={data.level.from}
								to={data.level.to}
								now={data.level.now}
								curves={data.level.curves}
								percent={data.level.percent}
								label={data.chartLabel}
								describedby="level-summary"
							/>
						{:else if points < 2}
							<p>Only one estimate in this range, so there is no line to draw.</p>
						{:else}
							<p>Nothing of this medication is estimated to be active in this range.</p>
						{/if}
					</Card.Content>
				</Card.Root>
				<Collapsible.Root>
					<Collapsible.Trigger>Chart data</Collapsible.Trigger>
					<Collapsible.Content>
						<Table.Root label="Chart data" class="[&_tbody_th]:min-w-24 [&_tbody_th]:whitespace-normal [&_td]:px-2 [&_td]:whitespace-nowrap [&_th]:px-2">
							<Table.Header>
								<Table.Row>
									<Table.Head>Medication</Table.Head>
									<Table.Head>Now</Table.Head>
									<Table.Head>Peak</Table.Head>
									<Table.Head>On</Table.Head>
									<Table.Head>Lowest</Table.Head>
									<Table.Head>On</Table.Head>
								</Table.Row>
							</Table.Header>
							<Table.Body>
								{#each curves as c (c.key)}
									<Table.Row>
										<Table.Head scope="row">{c.name}</Table.Head>
										<Table.Cell>{c.nowAmount}</Table.Cell>
										<Table.Cell>{c.peak?.amount ?? '—'}</Table.Cell>
										<Table.Cell>{c.peak?.on ?? '—'}</Table.Cell>
										<Table.Cell>{c.trough?.amount ?? '—'}</Table.Cell>
										<Table.Cell>{c.trough?.on ?? '—'}</Table.Cell>
									</Table.Row>
								{/each}
							</Table.Body>
						</Table.Root>
						{#if planned.length > 0}
							<Table.Root label="Planned doses">
								<Table.Header>
									<Table.Row>
										<Table.Head>Planned</Table.Head>
									</Table.Row>
								</Table.Header>
								<Table.Body>
									{#each planned as p (p.key)}
										<Table.Row>
											<Table.Cell><NumberedLine number={p.number} text={p.text} /></Table.Cell>
										</Table.Row>
									{/each}
								</Table.Body>
							</Table.Root>
						{/if}
					</Collapsible.Content>
				</Collapsible.Root>
			</div>
			<div class="flex min-w-0 flex-col gap-4" id="level-summary">
				<Card.Root>
					<Card.Header><Card.Title level={2}>Now</Card.Title></Card.Header>
					<Card.Content class="flex flex-col gap-1">
						{#each curves as c (c.key)}
							<NumberedLine number={c.number} text={c.now} />
						{/each}
					</Card.Content>
				</Card.Root>
				<Card.Root>
					<Card.Header><Card.Title level={2}>Peaks and troughs in this range</Card.Title></Card.Header>
					<Card.Content class="flex flex-col gap-2">
						{#each curves as c (c.key)}
							<div class="flex flex-col">
								<p class="font-semibold">{c.name}</p>
								{#if c.peak && c.trough}
									<p>Peak {c.peak.amount} on {c.peak.on}</p>
									<p>Lowest {c.trough.amount} on {c.trough.on}</p>
								{:else}
									<p>No estimate in this range.</p>
								{/if}
							</div>
						{/each}
					</Card.Content>
				</Card.Root>
				{#if data.sideEffects}
					<Card.Root>
						<Card.Header><Card.Title level={2}>Side effects in this range</Card.Title></Card.Header>
						<Card.Content class="flex flex-col gap-1">
							{#each data.sideEffects.list as e (e.id)}
								<p>{e.text}</p>
							{:else}
								<p>No side effects in this range.</p>
							{/each}
						</Card.Content>
					</Card.Root>
					{#if data.sideEffects.thirds.length > 0}
						<Card.Root>
							<Card.Header><Card.Title level={2}>When in the dosing interval</Card.Title></Card.Header>
							<Card.Content class="flex flex-col gap-1">
								{#each data.sideEffects.thirds as t, ti (ti)}
									{#if data.sideEffects.thirds.length > 1}
										<p class="font-semibold">{t.curve}</p>
									{/if}
									{#each t.rows as r, ri (ri)}
										<p>{r.effect} {r.text}</p>
									{/each}
								{/each}
							</Card.Content>
						</Card.Root>
					{/if}
				{/if}
				{#if planned.length > 0}
					<Card.Root>
						<Card.Header><Card.Title level={2}>Planned</Card.Title></Card.Header>
						<Card.Content class="flex flex-col gap-1">
							{#each planned as p (p.key)}
								<NumberedLine number={p.number} text={p.text} />
							{/each}
						</Card.Content>
					</Card.Root>
				{/if}
				<Collapsible.Root>
					<Collapsible.Trigger>How this is worked out</Collapsible.Trigger>
					<Collapsible.Content>
						<div class="flex flex-col gap-2">
							{#each curves as c (c.key)}
								<p>{c.worked}</p>
								<p>{c.source}</p>
							{/each}
							<p>It does not know your weight, your kidneys, where you injected or what you ate.</p>
						</div>
					</Collapsible.Content>
				</Collapsible.Root>
			</div>
		</div>
	{/if}
</div>
