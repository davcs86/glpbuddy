<script lang="ts">
	import { Button, Card, cn, Field, Input, PageHeader, Table } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../lib/app.js';

	let { data } = $props();
</script>

<svelte:head><title>Insights · {appName}</title></svelte:head>

{#snippet bar(share: number)}
	<svg aria-hidden="true" focusable="false" class="h-2.5 w-24" viewBox="0 0 100 10" preserveAspectRatio="none">
		<rect width={Math.max(2, share * 100)} height="10" rx="2" class="fill-primary" />
	</svg>
{/snippet}

<div class="flex flex-col gap-4.5 xl:mx-auto xl:w-230">
	<PageHeader title="Insights" />
	<div class="flex max-w-180 flex-col gap-3.5 xl:max-w-none">
		<nav aria-label="Range" class="flex flex-wrap gap-1 rounded-(--radius-control) bg-muted p-1">
			{#each data.ranges as r (r.value)}
				<a
					href={r.href}
					aria-current={data.range === r.value ? 'page' : undefined}
					class={cn(
						'flex min-h-11 flex-1 items-center justify-center rounded-(--radius-input) px-2 text-center text-sm font-semibold text-muted-foreground',
						data.range === r.value && 'bg-card text-foreground shadow-xs'
					)}
				>
					{r.label}
				</a>
			{/each}
		</nav>
		{#if data.range === 'custom'}
			<form method="GET" class="flex flex-col gap-3.5">
				<input type="hidden" name="range" value="custom" />
				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<Field label="From">
						{#snippet children(control)}
							<Input {...control} type="date" name="from" value={data.from} />
						{/snippet}
					</Field>
					<Field label="To">
						{#snippet children(control)}
							<Input {...control} type="date" name="to" value={data.to} />
						{/snippet}
					</Field>
				</div>
				{#if data.medicationId && data.medications.length > 1}
					<input type="hidden" name="medication" value={data.medicationId} />
				{/if}
				<Button type="submit" variant="outline">Show</Button>
			</form>
		{/if}
		{#if data.refusal}
			<p role="alert" class="font-semibold text-destructive">{data.refusal}</p>
		{/if}
		{#if data.medications.length > 1}
			<form method="GET" class="flex flex-col gap-2">
				<input type="hidden" name="range" value={data.range} />
				{#if data.range === 'custom'}
					<input type="hidden" name="from" value={data.from} />
					<input type="hidden" name="to" value={data.to} />
				{/if}
				<Field label="Medication">
					{#snippet children(control)}
						<select
							{...control}
							name="medication"
							class="h-(--control-height) w-full min-w-0 rounded-(--radius-input) border border-input bg-background px-3 text-(length:--font-size-input) text-foreground shadow-xs focus-visible:border-primary focus-visible:ring-3 focus-visible:ring-primary/32 focus-visible:outline-none"
						>
							{#each data.medications as m (m.id)}
								<option value={m.id} selected={m.id === data.medicationId}>{m.name}</option>
							{/each}
						</select>
					{/snippet}
				</Field>
				<Button type="submit" variant="outline">Show</Button>
			</form>
		{/if}
	</div>
	{#if !data.refusal}
		<p class="max-w-180 text-muted-foreground">{data.sentence}</p>
		<Card.Root>
			<Card.Header><Card.Title level={2}>By dose</Card.Title></Card.Header>
			<Card.Content>
				{#if data.byDose.length === 0}
					<p>No doses in this range.</p>
				{:else}
					<ul class="flex flex-col divide-y lg:hidden">
						{#each data.byDose as p (p.key)}
							<li class="flex flex-col gap-1 py-3 first:pt-0 last:pb-0">
								<h3 class="font-semibold">
									{p.amount} <span class="font-normal text-muted-foreground">{p.dates}</span>
								</h3>
								<p>{p.count}</p>
								{#if p.weights}<p>{p.weights}</p>{/if}
								{#if p.change}<p>{p.change}{p.perWeek && ` · ${p.perWeek} per week`}</p>{/if}
								{@render bar(p.bar)}
							</li>
						{/each}
					</ul>
					<div class="hidden lg:block">
						<Table.Root label="By dose">
							<Table.Header>
								<Table.Row>
									<Table.Head>Amount</Table.Head>
									<Table.Head>Dates</Table.Head>
									<Table.Head>Doses</Table.Head>
									<Table.Head>Weeks</Table.Head>
									{#if data.showWeights}
										<Table.Head>Weight at start → end</Table.Head>
										<Table.Head>Change</Table.Head>
										<Table.Head>Per week</Table.Head>
									{/if}
									<Table.Head><span class="sr-only">Bar</span></Table.Head>
								</Table.Row>
							</Table.Header>
							<Table.Body>
								{#each data.byDose as p (p.key)}
									<Table.Row>
										<Table.Head scope="row">{p.amount}</Table.Head>
										<Table.Cell>{p.dates}</Table.Cell>
										<Table.Cell>{p.doses}</Table.Cell>
										<Table.Cell>{p.weeks}</Table.Cell>
										{#if data.showWeights}
											<Table.Cell>{p.weights ?? '—'}</Table.Cell>
											<Table.Cell>{p.change ?? '—'}</Table.Cell>
											<Table.Cell>{p.perWeek ?? '—'}</Table.Cell>
										{/if}
										<Table.Cell>{@render bar(p.bar)}</Table.Cell>
									</Table.Row>
								{/each}
							</Table.Body>
						</Table.Root>
					</div>
				{/if}
			</Card.Content>
		</Card.Root>
		{#if data.sites}
			<Card.Root>
				<Card.Header><Card.Title level={2}>By injection site</Card.Title></Card.Header>
				<Card.Content>
					{#if data.sites.length === 0}
						<p>No injections in this range.</p>
					{:else}
						<ul class="flex flex-col divide-y lg:hidden">
							{#each data.sites as s (s.key)}
								<li class="flex flex-col gap-1 py-3 first:pt-0 last:pb-0">
									<h3 class="font-semibold">{s.label}</h3>
									<p>{s.count}</p>
									<p class="wrap-anywhere">Side effects within 7 days after: {s.effects}</p>
									{@render bar(s.bar)}
								</li>
							{/each}
						</ul>
						<div class="hidden lg:block">
							<Table.Root label="By injection site">
								<Table.Header>
									<Table.Row>
										<Table.Head>Site</Table.Head>
										<Table.Head>Injections</Table.Head>
										<Table.Head>Last used</Table.Head>
										<Table.Head>Side effects within 7 days after</Table.Head>
										<Table.Head><span class="sr-only">Bar</span></Table.Head>
									</Table.Row>
								</Table.Header>
								<Table.Body>
									{#each data.sites as s (s.key)}
										<Table.Row>
											<Table.Head scope="row">{s.label}</Table.Head>
											<Table.Cell>{s.injections}</Table.Cell>
											<Table.Cell>{s.last}</Table.Cell>
											<Table.Cell>{s.effects}</Table.Cell>
											<Table.Cell>{@render bar(s.bar)}</Table.Cell>
										</Table.Row>
									{/each}
								</Table.Body>
							</Table.Root>
						</div>
					{/if}
				</Card.Content>
			</Card.Root>
		{/if}
		<Card.Root>
			<Card.Header><Card.Title level={2}>Side effects by month</Card.Title></Card.Header>
			<Card.Content>
				{#if data.months.length === 0}
					<p>No side effects in this range.</p>
				{:else}
					<ul class="flex flex-col gap-1.5">
						{#each data.months as m (m.key)}
							<li class="wrap-anywhere">{m.label}: {m.text}</li>
						{/each}
					</ul>
				{/if}
			</Card.Content>
		</Card.Root>
		<Card.Root>
			<Card.Header><Card.Title level={2}>Intake, weekly averages</Card.Title></Card.Header>
			<Card.Content>
				{#if data.weeks.length === 0}
					<p>No intake in this range.</p>
				{:else}
					<ul class="flex flex-col gap-1.5">
						{#each data.weeks as w (w.key)}
							<li class="wrap-anywhere">{w.label}: {w.text}</li>
						{/each}
					</ul>
				{/if}
			</Card.Content>
		</Card.Root>
	{/if}
</div>
