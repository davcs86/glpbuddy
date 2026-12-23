<script lang="ts">
	import { enhance } from '$app/forms';
	import { Alert, Button, Card, Checkbox, PageHeader } from '@hom3lab/tenant-kit-ui';
	import BodyMap from '../../../lib/components/BodyMap.svelte';
	import RecordSheet from '../../../lib/components/RecordSheet.svelte';
	import { inSheet, savedInPage } from '../../../lib/sheet.js';
	import { appName } from '../../../lib/app.js';

	let { data, form } = $props();
	const next = $derived(data.sites.find((s) => s.next));
	const times = (n: number) => (n === 1 ? 'used once' : `used ${n} times`);
</script>

<svelte:head><title>Injection sites · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:pr-50">
	<PageHeader title="Injection sites" />
	{#if !data.hasInjection}
		<Card.Root class="border-dashed">
			<Card.Content class="flex flex-col gap-2">
				<p>You have no injections</p>
				<Button href="/medications/new" data-drawer="Add medication" onclick={inSheet}>Add medication</Button>
			</Card.Content>
		</Card.Root>
	{:else}
		{#if next}
			<p class="text-lg font-semibold">Next: {next.label}</p>
		{/if}
		<p>The next site is the one you used longest ago. You can always pick another.</p>
		<BodyMap sites={data.sites} mode="show" />
		<Card.Root>
			<Card.Content class="flex flex-col divide-y">
				{#each data.oldest as s (s.site)}
					<p class="flex min-h-11 flex-col justify-center py-2 md:flex-row md:items-center md:justify-start md:gap-x-1">
						<span class="font-semibold">{s.label}</span>
						<span class="hidden md:inline" aria-hidden="true">·</span>
						<span>
							{s.lastUsed ? `last used ${s.lastUsed} · ${times(s.timesUsed)}` : 'not used yet'}{s.next
								? ' · Next'
								: ''}{s.enabled ? '' : ' · Off'}
						</span>
					</p>
				{/each}
			</Card.Content>
		</Card.Root>
		<form
			method="POST"
			class="flex flex-col gap-3.5"
			use:enhance={savedInPage()}
		>
			<fieldset class="grid min-w-0 gap-2">
				<legend class="mb-2 font-heading text-lg">Sites you use</legend>
				{#if form?.saved}
					<Alert.Root><Alert.Description>Saved</Alert.Description></Alert.Root>
				{/if}
				{#if form?.error}
					<Alert.Root role="alert"><Alert.Description>{form.error}</Alert.Description></Alert.Root>
				{/if}
				{#each data.sites as s (s.site)}
					<Checkbox name="enabled" value={s.site} checked={s.enabled}>{s.label}</Checkbox>
				{/each}
			</fieldset>
			<Button type="submit">Save</Button>
		</form>
	{/if}
</div>

<RecordSheet />
