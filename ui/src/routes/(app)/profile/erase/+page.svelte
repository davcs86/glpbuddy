<script lang="ts">
	import { Alert, Button, Field, Input, PageHeader } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../../lib/app.js';

	let { data, form } = $props();
	const needSso = $derived(form?.needSso === true || data.ssoFailed);
</script>

<svelte:head><title>Erase everything I recorded · {appName}</title></svelte:head>

<div class="flex max-w-112 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:pr-118">
	<PageHeader class="mb-0" title="Erase everything I recorded" back={{ href: '/profile', label: 'Profile' }} />
	<p>
		This deletes everything you recorded: medications, doses, weights, side effects, intake, schedules, reminders
		on your devices and your profile. It cannot be undone. Copies inside the server’s backups disappear as those
		backups expire.
	</p>
	<p>
		Your account stays, empty: glpbuddy cannot delete accounts. You are signed out everywhere. Ask an administrator
		to disable it if you no longer want it.
	</p>
	<div class="flex flex-wrap items-center gap-x-3 gap-y-2">
		<p>Want a copy first?</p>
		<Button href="/export" variant="outline">Export my data</Button>
	</div>
	{#if needSso}
		<Alert.Root variant="destructive">
			<Alert.Description>
				{#if data.ssoFailed}
					Single sign-on did not confirm it was you. Try again.
				{:else}
					You sign in with single sign-on, so confirm it is you with a fresh sign-in first.
				{/if}
			</Alert.Description>
		</Alert.Root>
		{#if data.ssoOffered}
			<form method="POST" action="?/sso">
				<Button type="submit" size="lg">Confirm with single sign-on</Button>
			</form>
		{/if}
	{:else}
		<form method="POST" action="?/erase" class="flex flex-col gap-3.5" novalidate>
			<Field label="Type your username to confirm" error={form?.error}>
				{#snippet children(control)}
					<Input
						{...control}
						name="username"
						autocomplete="off"
						autocapitalize="none"
						spellcheck={false}
						value={form?.typed ?? ''}
					/>
				{/snippet}
			</Field>
			<Button type="submit" size="lg" variant="destructive">Erase everything I recorded</Button>
		</form>
	{/if}
</div>
