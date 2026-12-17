<script lang="ts">
	import { Button, Card, Checkbox, cn, Field, Input, PageHeader } from '@hom3lab/tenant-kit-ui';
	import RecordSheet from '../../../lib/components/RecordSheet.svelte';
	import { inSheet } from '../../../lib/sheet.js';
	import { appName } from '../../../lib/app.js';

	let { data } = $props();
	const ranges = [
		{ value: '7d', label: 'Last 7 days' },
		{ value: '30d', label: 'Last 30 days' },
		{ value: 'custom', label: 'Custom' }
	];
</script>

<svelte:head><title>Timeline · {appName}</title></svelte:head>

<div class="flex flex-col gap-4.5 xl:mx-auto xl:w-230">
	<PageHeader title="Timeline">
		{#snippet actions()}
			{#if data.canLog}
				<Button href="/doses/new" data-drawer="Log dose" onclick={inSheet}>Log dose</Button>
			{/if}
		{/snippet}
	</PageHeader>
	<div class="grid max-w-180 grid-cols-1 gap-4.5 xl:max-w-none xl:grid-cols-2 xl:gap-x-6">
		<div class="flex flex-col gap-3.5">
			<nav aria-label="Range" class="flex flex-wrap gap-1 rounded-(--radius-control) bg-muted p-1">
				{#each ranges as r (r.value)}
					<a
						href="?range={r.value}{data.typesQuery}"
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
					{#each data.typesQuery ? data.kinds.filter((k) => k.checked) : [] as k (k.value)}
						<input type="hidden" name="types" value={k.value} />
					{/each}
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
					<Button type="submit" variant="outline">Show</Button>
				</form>
			{/if}
			<form method="GET" class="flex flex-col gap-2">
				<input type="hidden" name="range" value={data.range} />
				{#if data.range === 'custom'}
					<input type="hidden" name="from" value={data.from} />
					<input type="hidden" name="to" value={data.to} />
				{/if}
				<fieldset class="flex min-w-0 flex-wrap gap-x-4">
					<legend class="mb-1 text-(length:--font-size-secondary-sm) text-muted-foreground">Show</legend>
					{#each data.kinds as k (k.value)}
						<Checkbox name="types" value={k.value} checked={k.checked}>{k.label}</Checkbox>
					{/each}
				</fieldset>
				<Button type="submit" variant="outline">Show</Button>
			</form>
		</div>
		<div class="flex flex-col gap-4.5">
			{#if data.days.length === 0}
				<Card.Root class="border-dashed">
					<Card.Content><p>{data.ever ? 'Nothing in this range' : 'Nothing logged yet'}</p></Card.Content>
				</Card.Root>
			{/if}
			{#each data.days as day (day.day)}
				<section class="flex flex-col gap-2" aria-labelledby="day-{day.day}">
					<h2 id="day-{day.day}" class="font-heading">{day.label}</h2>
					<Card.Root>
						<Card.Content class="flex flex-col divide-y">
							{#each day.rows as d (d.id)}
								{#if d.kind === 'dose'}
									<a
										href="/doses/{d.id}"
										data-drawer="Edit dose"
										onclick={inSheet}
										class="flex min-h-14 items-center gap-3 py-2 wrap-anywhere hover:underline"
									>
										<span class="tabular-nums text-muted-foreground">{d.time}</span>
										<span>Dose · {d.medication} {d.amount}{d.siteLabel ? ` · ${d.siteLabel}` : ''}{d.mcp ? ' · added through MCP' : ''}</span>
									</a>
								{:else if d.kind === 'weight'}
									<a
										href="/weight/{d.id}"
										data-drawer="Edit weight"
										onclick={inSheet}
										class="flex min-h-14 items-center gap-3 py-2 wrap-anywhere hover:underline"
									>
										<span class="tabular-nums text-muted-foreground">{d.time}</span>
										<span>Weight · {d.value}{d.mcp ? ' · added through MCP' : ''}</span>
									</a>
								{:else if d.kind === 'side_effect'}
									<a
										href="/side-effects/{d.id}"
										data-drawer="Edit side effect"
										onclick={inSheet}
										class="flex min-h-14 items-center gap-3 py-2 wrap-anywhere hover:underline"
									>
										<span class="tabular-nums text-muted-foreground">{d.time}</span>
										<span>Side effect · {d.effect}{d.severity ? ` · ${d.severity}` : ''}{d.mcp ? ' · added through MCP' : ''}</span>
									</a>
								{:else if d.kind === 'intake'}
									<a
										href="/intake/{d.id}"
										data-drawer="Edit {d.label.toLowerCase()}"
										onclick={inSheet}
										class="flex min-h-14 items-center gap-3 py-2 wrap-anywhere hover:underline"
									>
										<span class="tabular-nums text-muted-foreground">{d.time}</span>
										<span>{d.label} · {d.value}{d.mcp ? ' · added through MCP' : ''}</span>
									</a>
								{:else}
									<p class="flex min-h-14 items-center gap-3 py-2 wrap-anywhere">
										<span class="tabular-nums text-muted-foreground">{d.time}</span>
										<span>Skipped · {d.medication} {d.amount}</span>
									</p>
								{/if}
							{/each}
						</Card.Content>
					</Card.Root>
					{#if day.total}
						<p class="text-muted-foreground">
							Day total: protein {day.total.protein} · calories {day.total.calories} · water {day.total.water}
						</p>
					{/if}
				</section>
			{/each}
			{#if data.older}
				<Button href={data.older} variant="ghost">Older</Button>
			{/if}
		</div>
	</div>
</div>

<RecordSheet />
