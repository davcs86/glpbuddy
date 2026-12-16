<script lang="ts">
	import { Button, Card, PageHeader } from '@hom3lab/tenant-kit-ui';
	import ProfileFields from '../../lib/components/ProfileFields.svelte';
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
				<Button href="/manage/erase" variant="secondary">Erase a record</Button>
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
		<PageHeader title="Home" description={signedIn} />
		<p>Nothing recorded yet.</p>
	{/if}
</div>
