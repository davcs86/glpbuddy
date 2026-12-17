<script lang="ts">
	import { enhance } from '$app/forms';
	import { Alert, Button, Card, PageHeader } from '@hom3lab/tenant-kit-ui';
	import ProfileFields from '../../../lib/components/ProfileFields.svelte';
	import BodyFields from '../../../lib/components/BodyFields.svelte';
	import TargetFields from '../../../lib/components/TargetFields.svelte';
	import { heightUnitName, weightUnitName } from '../../../lib/weight.js';
	import { OPERATOR_SENTENCE } from '../../../lib/glp.js';
	import { appName } from '../../../lib/app.js';

	let { data, form } = $props();
	const values = $derived(form?.values ?? data.profile);
</script>

<svelte:head><title>Profile · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5">
	<PageHeader title="Profile" />
	<form
		method="POST"
		class="flex max-w-112 flex-col gap-3.5"
		novalidate
		use:enhance={() =>
			async ({ update }) => {
				await update({ reset: false });
			}}
	>
		{#if form?.saved}
			<Alert.Root><Alert.Description>Saved</Alert.Description></Alert.Root>
		{/if}
		<ProfileFields {values} errors={form?.errors} zones={data.zones} />
		<BodyFields
			heightUnit={heightUnitName(values.heightShown)}
			weightUnit={weightUnitName(values.goalShown)}
			height={values.height}
			goal={values.goal}
			heightKept={values.heightKept}
			goalKept={values.goalKept}
			errors={form?.errors}
		/>
		<TargetFields targets={values.targets} errors={form?.errors} />
		<p class="text-muted-foreground">
			Future doses keep their clock time in the new time zone. Past entries do not move.
		</p>
		<p class="text-muted-foreground">
			Your entries are kept exactly as you typed them and shown in the new unit.
		</p>
		<Button type="submit" size="lg">Save</Button>
	</form>
	<Card.Root>
		<Card.Header><Card.Title>Sign-in</Card.Title></Card.Header>
		<Card.Content class="flex flex-col gap-2">
			<p>Password, single sign-on and your signed-in devices are on your account page.</p>
			<Button href="/account" variant="secondary">Account</Button>
		</Card.Content>
	</Card.Root>
	<Card.Root>
		<Card.Header><Card.Title>Your data</Card.Title></Card.Header>
		<Card.Content class="flex flex-col gap-2">
			<Button href="/export" variant="outline" class="text-center">Export</Button>
			<Button href="/profile/erase" variant="secondary" class="text-center whitespace-normal">
				Erase everything I recorded…
			</Button>
		</Card.Content>
	</Card.Root>
	<Card.Root>
		<Card.Header><Card.Title>Who can see what you record</Card.Title></Card.Header>
		<Card.Content class="flex flex-col gap-2">
			<p>Only you, inside glpbuddy. Administrators manage accounts and cannot open records.</p>
			<p>{OPERATOR_SENTENCE}</p>
		</Card.Content>
	</Card.Root>
</div>
