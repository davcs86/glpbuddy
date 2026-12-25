<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, Card, PageHeader, Table } from '@hom3lab/tenant-kit-ui';
	import EntryList from '../../../lib/components/EntryList.svelte';
	import EntryRow from '../../../lib/components/EntryRow.svelte';
	import SaveAlert from '../../../lib/components/SaveAlert.svelte';
	import ZoneLine from '../../../lib/components/ZoneLine.svelte';
	import { savedOnPage, type Told } from '../../../lib/saved.js';
	import { appName } from '../../../lib/app.js';

	let { data } = $props();
	let told = $state.raw<Told>();
</script>

<svelte:head><title>Intake · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:pr-50">
	<PageHeader class="mb-0" title="Intake" />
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
					>
						<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
							<path d="M12 5v14M5 12h14" />
						</svg>
					</Button>
				</div>
			{/each}
			<div class="flex flex-wrap gap-2">
				{#each data.quick as q (q.value)}
					<form
						method="POST"
						action="?/quick"
						use:enhance={savedOnPage({
							tell: (t) => (told = t),
							message: 'Water added',
							undo: ({ id }) => (id ? { action: '/intake?/undo', data: { id } } : undefined),
							again: true
						})}
					>
						<input type="hidden" name="idempotency-key" value={q.key} />
						<input type="hidden" name="water_shown" value={data.unit} />
						<input type="hidden" name="amount" value={q.value} />
						<Button type="submit" variant="outline">{q.label}</Button>
					</form>
				{/each}
			</div>
			<SaveAlert {told} />
		</Card.Content>
	</Card.Root>
	<Card.Root>
		<Card.Header><Card.Title level={2}>Last 7 days</Card.Title></Card.Header>
		<Card.Content>
			<Table.Root label="Last 7 days" class="[&_td]:px-2 [&_td]:whitespace-nowrap [&_th]:px-2 [&_thead_th]:py-2 [&_thead_th]:align-bottom [&_thead_th]:whitespace-normal">
				<Table.Header>
					<Table.Row>
						<Table.Head>Day</Table.Head>
						{#each data.days.heads as head (head)}
							<Table.Head>{head}</Table.Head>
						{/each}
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#each data.days.rows as d (d.date)}
						<Table.Row>
							<Table.Head scope="row">{d.label}</Table.Head>
							{#each d.cells as cell, i (i)}
								<Table.Cell>{cell}</Table.Cell>
							{/each}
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
			<EntryList>
				{#each data.entries as e (e.id)}
					<EntryRow href="/intake/{e.id}" title="Edit {e.kind}" time={e.time} text={e.text} />
				{/each}
			</EntryList>
			{#if data.entries.length > 0}<ZoneLine zone={data.zone} />{/if}
			{#if data.older}
				<Button href={data.older} variant="ghost">Older</Button>
			{/if}
		</Card.Content>
	</Card.Root>
	<Button href="/profile" variant="outline">Set daily targets</Button>
</div>
