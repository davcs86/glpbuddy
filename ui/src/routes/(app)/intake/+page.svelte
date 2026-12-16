<script lang="ts">
	import { enhance, type SubmitFunction } from '$app/forms';
	import { Button, Card, PageHeader, Table, toast } from '@hom3lab/tenant-kit-ui';
	import RecordSheet from '../../../lib/components/RecordSheet.svelte';
	import { inSheet } from '../../../lib/sheet.js';
	import { appName } from '../../../lib/app.js';

	let { data } = $props();

	// A quick add redirects back here: with JavaScript the page refreshes and says what was done.
	const quickAdd: SubmitFunction = () => async ({ result, update }) => {
		await update();
		if (result.type === 'redirect') toast('Water added');
	};
</script>

<svelte:head><title>Intake · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5">
	<PageHeader title="Intake" />
	<Card.Root>
		<Card.Header><Card.Title level={2}>Today</Card.Title></Card.Header>
		<Card.Content class="flex flex-col gap-2">
			{#each data.today as row (row.kind)}
				<div class="flex items-center justify-between gap-3">
					<span class="min-w-0 wrap-anywhere">{row.text}</span>
					<Button
						href={row.href}
						variant="outline"
						size="icon"
						aria-label={row.add}
						title={row.add}
						data-drawer={row.add}
						onclick={inSheet}
					>
						<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
							<path d="M12 5v14M5 12h14" />
						</svg>
					</Button>
				</div>
			{/each}
			<form method="POST" action="?/quick" class="flex flex-wrap gap-2" use:enhance={quickAdd}>
				<input type="hidden" name="water_shown" value={data.unit} />
				{#each data.quick as q (q.value)}
					<Button type="submit" variant="outline" name="amount" value={q.value}>{q.label}</Button>
				{/each}
			</form>
		</Card.Content>
	</Card.Root>
	<Card.Root>
		<Card.Header><Card.Title level={2}>Last 7 days</Card.Title></Card.Header>
		<Card.Content>
			<Table.Root label="Last 7 days">
				<Table.Header>
					<Table.Row>
						<Table.Head>Day</Table.Head>
						<Table.Head>Protein</Table.Head>
						<Table.Head>Calories</Table.Head>
						<Table.Head>Water</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#each data.days as d (d.date)}
						<Table.Row>
							<Table.Head scope="row">{d.label}</Table.Head>
							<Table.Cell>{d.protein}</Table.Cell>
							<Table.Cell>{d.calories}</Table.Cell>
							<Table.Cell>{d.water}</Table.Cell>
						</Table.Row>
					{/each}
				</Table.Body>
			</Table.Root>
		</Card.Content>
	</Card.Root>
	<Card.Root>
		<Card.Header><Card.Title level={2}>Entries today</Card.Title></Card.Header>
		<Card.Content class="flex flex-col gap-2">
			{#if data.entries.length === 0}
				<p>Nothing logged today.</p>
			{/if}
			<div class="flex flex-col divide-y">
				{#each data.entries as e (e.id)}
					<a
						href="/intake/{e.id}"
						data-drawer="Edit {e.kind}"
						onclick={inSheet}
						class="flex min-h-14 items-center gap-3 py-2 wrap-anywhere hover:underline"
					>
						<span class="tabular-nums text-muted-foreground">{e.time}</span>
						<span>{e.text}</span>
					</a>
				{/each}
			</div>
			{#if data.older}
				<Button href={data.older} variant="ghost">Older</Button>
			{/if}
		</Card.Content>
	</Card.Root>
	<Button href="/profile" variant="outline">Set daily targets</Button>
</div>

<RecordSheet />
