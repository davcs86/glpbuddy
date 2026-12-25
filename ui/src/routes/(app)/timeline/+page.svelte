<script lang="ts">
	import { Button, Card, Checkbox, cn, Field, Fieldset, Input, PageHeader } from '@hom3lab/tenant-kit-ui';
	import EntryList from '../../../lib/components/EntryList.svelte';
	import EntryRow from '../../../lib/components/EntryRow.svelte';
	import FilterForm from '../../../lib/components/FilterForm.svelte';
	import ZoneLine from '../../../lib/components/ZoneLine.svelte';
	import { appName } from '../../../lib/app.js';

	let { data } = $props();
	const ranges = [
		{ value: '7d', label: 'Last 7 days' },
		{ value: '30d', label: 'Last 30 days' },
		{ value: 'custom', label: 'Custom' }
	];
	// With none ticked the list holds every kind, and says so.
	const ticked = () => data.kinds.map((k) => k.checked);
	let shown = $state(ticked());
	$effect.pre(() => {
		shown = ticked();
	});
	const mcp = (entry: { mcp: boolean }) => (entry.mcp ? ' · added through MCP' : '');
</script>

<svelte:head><title>Timeline · {appName}</title></svelte:head>

<div class="flex flex-col gap-4.5 xl:mx-auto xl:w-230">
	<PageHeader class="mb-0" title="Timeline">
		{#snippet actions()}
			{#if data.canLog && data.ever}
				<Button href="/doses/new" data-drawer="Log dose">Log dose</Button>
			{/if}
		{/snippet}
	</PageHeader>
	{#if !data.ever}
		<Card.Root class="max-w-180 border-dashed">
			<Card.Content class="flex flex-col gap-2">
				<p>Nothing logged yet</p>
				{#if data.canLog}
					<Button href="/doses/new" data-drawer="Log dose">Log dose</Button>
				{:else}
					<Button href="/medications/new" data-drawer="Add medication">Add medication</Button>
				{/if}
			</Card.Content>
		</Card.Root>
	{:else}
		<div class="grid max-w-180 grid-cols-1 gap-4.5 xl:max-w-none xl:grid-cols-2 xl:gap-x-6">
			<div class="flex flex-col gap-3.5">
				<nav aria-label="Range" class="flex flex-wrap gap-1 rounded-(--radius-control) bg-muted p-1">
					{#each ranges as r (r.value)}
						<a
							href="?range={r.value}{data.typesQuery}"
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
				{#if data.range === 'custom'}
					<form method="GET" class="flex flex-col gap-3.5">
						<input type="hidden" name="range" value="custom" />
						{#each data.typesQuery ? data.kinds.filter((k) => k.checked) : [] as k (k.value)}
							<input type="hidden" name="types" value={k.value} />
						{/each}
						<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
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
						<Button type="submit" variant="outline">Show these dates</Button>
					</form>
				{/if}
				<FilterForm>
					<input type="hidden" name="range" value={data.range} />
					{#if data.range === 'custom'}
						<input type="hidden" name="from" value={data.from} />
						<input type="hidden" name="to" value={data.to} />
					{/if}
					<Fieldset legend="Show">
						<div class="flex flex-wrap gap-2">
							{#each data.kinds as k, i (k.value)}
								<!-- The kit's chip (its ToggleGroup sends nothing without JavaScript), its box being the check. -->
								<label
									class="inline-flex min-h-(--target-min) items-center gap-2 rounded-(--radius-input) border border-border bg-card px-3 text-(length:--font-size-secondary) font-medium text-card-foreground has-checked:border-primary has-checked:bg-accent has-checked:font-(--control-weight) has-checked:text-accent-foreground"
								>
									<Checkbox name="types" value={k.value} bind:checked={shown[i]} />
									{k.label}
								</label>
							{/each}
						</div>
					</Fieldset>
				</FilterForm>
			</div>
			<div class="flex flex-col gap-4.5">
				{#if data.days.length === 0}
					<Card.Root class="border-dashed">
						<Card.Content><p>Nothing in this range</p></Card.Content>
					</Card.Root>
				{/if}
				{#each data.days as day (day.day)}
					<section class="flex flex-col gap-2" aria-labelledby="day-{day.day}">
						<h2 id="day-{day.day}" class="font-heading">{day.label}</h2>
						<Card.Root>
							<Card.Content>
								<EntryList>
									{#each day.rows as d (d.id)}
										{#if d.kind === 'dose'}
											<EntryRow
												href="/doses/{d.id}"
												title="Edit dose"
												time={d.time}
												text="Dose · {d.medication} {d.amount}{d.siteLabel ? ` · ${d.siteLabel}` : ''}{mcp(d)}"
											/>
										{:else if d.kind === 'weight'}
											<EntryRow
												href="/weight/{d.id}"
												title="Edit weight"
												time={d.time}
												text="Weight · {d.value}{mcp(d)}"
											/>
										{:else if d.kind === 'side_effect'}
											<EntryRow
												href="/side-effects/{d.id}"
												title="Edit side effect"
												time={d.time}
												text="Side effect · {d.effect}{d.severity ? ` · ${d.severity}` : ''}{mcp(d)}"
											/>
										{:else if d.kind === 'intake'}
											<EntryRow
												href="/intake/{d.id}"
												title="Edit {d.label.toLowerCase()}"
												time={d.time}
												text="{d.label} · {d.value}{mcp(d)}"
											/>
										{:else}
											<EntryRow time={d.time} text="Skipped · {d.medication} {d.amount}" />
										{/if}
									{/each}
								</EntryList>
							</Card.Content>
						</Card.Root>
						{#if day.total}
							<p class="text-muted-foreground">
								Day total: protein {day.total.protein} · calories {day.total.calories} · water {day.total.water}
							</p>
						{/if}
					</section>
				{/each}
				{#if data.days.length > 0}<ZoneLine zone={data.zone} />{/if}
				{#if data.older}
					<Button href={data.older} variant="ghost">Older</Button>
				{/if}
			</div>
		</div>
	{/if}
</div>
