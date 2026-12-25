<script lang="ts">
	import { enhance } from '$app/forms';
	import { Alert, Button, Card, FormErrorSummary, PageHeader } from '@hom3lab/tenant-kit-ui';
	import ProfileFields from '../../../lib/components/ProfileFields.svelte';
	import SaveAlert from '../../../lib/components/SaveAlert.svelte';
	import BodyFields from '../../../lib/components/BodyFields.svelte';
	import TargetFields from '../../../lib/components/TargetFields.svelte';
	import { heightUnitName, weightUnitName } from '../../../lib/weight.js';
	import { OPERATOR_SENTENCE } from '../../../lib/glp.js';
	import { appName } from '../../../lib/app.js';
	import { summaryOf } from '../../../lib/errors.js';
	import { savedOnPage, type Told } from '../../../lib/saved.js';

	let { data, form } = $props();
	const uid = $props.id();
	let told = $state.raw<Told>();
	const values = $derived(form?.values ?? data.profile);
	const summary = $derived(summaryOf(uid, form?.errors));
	const maintenance = $derived(data.profile.maintenance);
</script>

<svelte:head><title>Profile · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:pr-50">
	<PageHeader class="mb-0" title="Profile" />
	<form
		method="POST"
		class="flex max-w-112 flex-col gap-3.5"
		novalidate
		use:enhance={savedOnPage({ tell: (t) => (told = t), message: 'Profile saved' })}
	>
		{#if form?.saved}
			<Alert.Root><Alert.Description>Profile saved</Alert.Description></Alert.Root>
		{/if}
		<FormErrorSummary errors={summary} />
		<ProfileFields {uid} {values} errors={form?.errors} zones={data.zones} />
		<BodyFields
			{uid}
			heightUnit={heightUnitName(values.heightShown)}
			weightUnit={weightUnitName(values.goalShown)}
			height={values.height}
			goal={values.goal}
			heightKept={values.heightKept}
			goalKept={values.goalKept}
			errors={form?.errors}
		/>
		<fieldset class="grid min-w-0 gap-3.5">
			<legend class="mb-2 font-heading">Maintenance</legend>
			{#if maintenance}
				<p>On since {maintenance.since}. Band {maintenance.band}.</p>
				<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
					<Button href="/profile/maintenance" variant="outline" data-drawer="Edit maintenance">Edit</Button>
					<Button href="/profile/maintenance/off" variant="outline" data-drawer="Turn off maintenance">
						Turn off
					</Button>
				</div>
			{:else}
				<p>Off</p>
				<Button href="/profile/maintenance" variant="outline" data-drawer="Turn on maintenance">
					Turn on…
				</Button>
			{/if}
		</fieldset>
		<TargetFields {uid} targets={values.targets} errors={form?.errors} />
		<SaveAlert {told} />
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
