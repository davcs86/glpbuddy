<script lang="ts">
	import { enhance } from '$app/forms';
	import { Alert, Button, Card, PageHeader, toast } from '@hom3lab/tenant-kit-ui';
	import RecordSheet from '../../../lib/components/RecordSheet.svelte';
	import { inSheet } from '../../../lib/sheet.js';
	import { appName } from '../../../lib/app.js';

	let { data, form } = $props();
	const doses = (n: number) => (n === 1 ? '1 dose' : `${n} doses`);
</script>

<svelte:head><title>Medications · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5">
	<PageHeader title="Medications">
		{#snippet actions()}
			{#if data.full}
				<p class="text-muted-foreground">Archive one to add another</p>
			{:else}
				<Button href="/medications/new" data-drawer="Add medication" onclick={inSheet}>
					Add medication
				</Button>
			{/if}
		{/snippet}
	</PageHeader>
	{#if data.active.length === 0}
		<Card.Root class="border-dashed">
			<Card.Content><p>No medications yet.</p></Card.Content>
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
								<p class="text-muted-foreground">Next dose {m.schedule.next.date}</p>
							{:else if m.schedule?.paused}
								<p class="text-muted-foreground">Paused</p>
							{/if}
						</div>
						<div class="flex flex-wrap gap-2">
							<Button
								href="/medications/{m.id}/schedule"
								variant="outline"
								data-drawer="Schedule for {m.name}"
								onclick={inSheet}
							>
								{m.schedule?.scheduled ? 'Schedule' : 'Set a schedule'}<span class="sr-only"> {m.name}</span>
							</Button>
							<Button
								href="/medications/{m.id}"
								variant="outline"
								data-drawer="Edit medication"
								onclick={inSheet}
							>
								Edit<span class="sr-only"> {m.name}</span>
							</Button>
						</div>
					</div>
				{/each}
			</Card.Content>
		</Card.Root>
	{/if}
	{#if data.archived.length > 0}
		<section class="flex flex-col gap-2" aria-labelledby="archived">
			<h2 id="archived" class="font-heading text-lg">Archived</h2>
			{#if form?.restore}
				<Alert.Root role="alert"><Alert.Description>{form.restore}</Alert.Description></Alert.Root>
			{/if}
			<Card.Root>
				<Card.Content class="flex flex-col divide-y">
					{#each data.archived as m (m.id)}
						<form
							method="POST"
							action="?/restore"
							class="flex min-h-14 items-center justify-between gap-3 py-2"
							use:enhance={() =>
								async ({ result, update }) => {
									await update();
									if (result.type === 'success') toast('Medication restored');
								}}
						>
							<input type="hidden" name="id" value={m.id} />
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
						</form>
					{/each}
				</Card.Content>
			</Card.Root>
		</section>
	{/if}
</div>

<RecordSheet />
