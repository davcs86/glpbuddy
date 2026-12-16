<script lang="ts">
	import { Button, Card, PageHeader } from '@hom3lab/tenant-kit-ui';
	import ProfileFields from '../../lib/components/ProfileFields.svelte';
	import RecordSheet from '../../lib/components/RecordSheet.svelte';
	import { inSheet } from '../../lib/sheet.js';
	import { OPERATOR_SENTENCE } from '../../lib/glp.js';
	import { appName } from '../../lib/app.js';

	let { data, form } = $props();
	const signedIn = $derived(`Signed in as ${data.user.username}`);
	const empty = { displayName: '', timeZone: '', weightUnit: 'kg', heightUnit: 'cm', waterUnit: 'ml' };
</script>

<svelte:head><title>{appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5">
	{#if data.mode === 'manager'}
		<PageHeader title={appName} description={signedIn} />
		<Card.Root>
			<Card.Content class="flex flex-col gap-2">
				<p>This account manages people. It has no record of its own.</p>
				<Button href="/admin/users" variant="secondary">Manage people</Button>
			</Card.Content>
		</Card.Root>
	{:else if data.mode === 'welcome'}
		<PageHeader title="Welcome to glpbuddy" description={signedIn} />
		<Card.Root class="max-w-112">
			<Card.Header><Card.Title>Who can see what you record</Card.Title></Card.Header>
			<Card.Content class="flex flex-col gap-2">
				<p>Only you, inside glpbuddy. Administrators manage accounts and cannot open records.</p>
				<p>{OPERATOR_SENTENCE}</p>
			</Card.Content>
		</Card.Root>
		<form method="POST" action="?/welcome" class="flex max-w-112 flex-col gap-3.5" novalidate>
			<ProfileFields values={form?.values ?? empty} errors={form?.errors} zones={data.zones} guessZone />
			<Button type="submit" size="lg">Start</Button>
		</form>
	{:else}
		<PageHeader title="Home" description={signedIn}>
			{#snippet actions()}
				{#if data.hasMedication}
					<Button href="/doses/new" data-drawer="Log dose" onclick={inSheet}>Log dose</Button>
				{/if}
			{/snippet}
		</PageHeader>
		{#if !data.hasMedication}
			<Card.Root>
				<Card.Content class="flex flex-col gap-2">
					<p>Add your medication to start.</p>
					<Button href="/medications/new" data-drawer="Add medication" onclick={inSheet}>
						Add your medication
					</Button>
				</Card.Content>
			</Card.Root>
		{/if}
		{#if data.suggested}
			<Card.Root>
				<Card.Header><Card.Title level={2}>Suggested site</Card.Title></Card.Header>
				<Card.Content class="flex flex-col gap-2">
					<p>
						<span class="font-semibold">{data.suggested.label}</span> ·
						{data.suggested.lastUsed ? `last used ${data.suggested.lastUsed}` : 'not used yet'}
					</p>
					<Button href="/sites" variant="outline">See all sites</Button>
				</Card.Content>
			</Card.Root>
		{/if}
		{#if data.latest.length > 0}
			<Card.Root>
				<Card.Header><Card.Title level={2}>Latest entries</Card.Title></Card.Header>
				<Card.Content class="flex flex-col gap-2">
					<div class="flex flex-col divide-y">
						{#each data.latest as d (d.id)}
							<a
								href="/doses/{d.id}"
								data-drawer="Edit dose"
								onclick={inSheet}
								class="flex min-h-14 items-center gap-3 py-2 wrap-anywhere hover:underline"
							>
								<span class="tabular-nums text-muted-foreground">{d.when}</span>
								<span>Dose · {d.medication} {d.amount}{d.siteLabel ? ` · ${d.siteLabel}` : ''}</span>
							</a>
						{/each}
					</div>
					<Button href="/timeline" variant="outline">Timeline</Button>
				</Card.Content>
			</Card.Root>
		{/if}
		<RecordSheet />
	{/if}
</div>
