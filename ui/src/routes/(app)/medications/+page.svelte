<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, Card, PageHeader } from '@hom3lab/tenant-kit-ui';
	import SaveAlert from '../../../lib/components/SaveAlert.svelte';
	import ZoneLine from '../../../lib/components/ZoneLine.svelte';
	import { savedOnPage, type Told } from '../../../lib/saved.js';
	import { appName } from '../../../lib/app.js';

	let { data, form } = $props();
	/** The Restore that failed last. */
	let failed = $state.raw<{ id: string; told?: Told }>();
	/** What the sheet of a medication offers: from the catalogue there is nothing to edit. */
	const offers = (m: { custom: boolean; doseCount: number }) => (m.custom ? 'Edit' : m.doseCount > 0 ? 'Archive' : 'Delete');
	const doses = (n: number) => (n === 1 ? '1 dose' : `${n} doses`);
</script>

<svelte:head><title>Medications · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:pr-50">
	<PageHeader class="mb-0" title="Medications">
		{#snippet actions()}
			{#if data.full}
				<p class="text-muted-foreground">Archive one to add another</p>
			{:else}
				<Button href="/medications/new" data-drawer="Add medication">
					Add medication
				</Button>
			{/if}
		{/snippet}
	</PageHeader>
	{#if data.active.length === 0}
		<Card.Root class="border-dashed">
			<Card.Content><p>{data.archived.length > 0 ? 'No active medications.' : 'No medications yet.'}</p></Card.Content>
		</Card.Root>
	{:else}
		<Card.Root>
			<Card.Content class="flex flex-col divide-y">
				{#each data.active as m (m.id)}
					<div class="flex min-h-14 flex-wrap items-center justify-between gap-3 py-2">
						<div class="min-w-0 wrap-anywhere">
							<p>
								<span class="font-semibold">{m.name}</span> · {m.routeWord} ·
								{m.schedule?.scheduled ? m.schedule.plan : 'no schedule'}
							</p>
							{#if m.schedule?.next}
								<p class="text-muted-foreground">
									{m.schedule.next.late ? m.schedule.next.line : `Next dose ${m.schedule.next.date}`}
								</p>
							{:else if m.schedule?.paused}
								<p class="text-muted-foreground">Paused</p>
							{/if}
						</div>
						<div class="flex flex-wrap gap-2">
							<Button
								href="/medications/{m.id}/schedule"
								variant="outline"
								data-drawer="Schedule for {m.name}"
							>
								{m.schedule?.scheduled ? 'Schedule' : 'Set a schedule'}<span class="sr-only"> {m.name}</span>
							</Button>
							<Button
								href="/medications/{m.id}"
								variant="outline"
								data-drawer="{offers(m)} medication"
							>
								{offers(m)}<span class="sr-only"> {m.name}</span>
							</Button>
						</div>
					</div>
				{/each}
			</Card.Content>
		</Card.Root>
		{#if data.active.some((m) => m.schedule?.next?.late)}<ZoneLine zone={data.zone} />{/if}
	{/if}
	{#if data.archived.length > 0}
		<section class="flex flex-col gap-2" aria-labelledby="archived">
			<h2 id="archived" class="font-heading text-lg">Archived</h2>
			<Card.Root>
				<Card.Content class="flex flex-col divide-y">
					{#each data.archived as m (m.id)}
						<form
							method="POST"
							action="?/restore"
							class="flex flex-col gap-2 py-2"
							use:enhance={savedOnPage({
								tell: (told) => (failed = { id: m.id, told }),
								message: ({ paused }) =>
									paused ? 'Medication restored. Its schedule is paused.' : 'Medication restored',
								next: ({ paused }) =>
									paused
										? { label: 'Schedule', href: `/medications/${m.id}/schedule`, title: `Schedule for ${m.name}` }
										: undefined,
								again: true
							})}
						>
							<input type="hidden" name="id" value={m.id} />
							<div class="flex min-h-10 items-center justify-between gap-3">
								<p class="min-w-0 wrap-anywhere">
									<span class="font-semibold">{m.name}</span> ·
									{#if m.doseCount > 0}
										{m.firstDose} to {m.lastDose} · {doses(m.doseCount)}
									{:else}
										no doses
									{/if}
								</p>
								<Button type="submit" variant="outline">
									Restore<span class="sr-only"> {m.name}</span>
								</Button>
							</div>
							<SaveAlert
								told={failed?.id === m.id ? failed.told : undefined}
								refusal={form?.id === m.id ? form.message : undefined}
							/>
						</form>
					{/each}
				</Card.Content>
			</Card.Root>
		</section>
	{/if}
</div>
