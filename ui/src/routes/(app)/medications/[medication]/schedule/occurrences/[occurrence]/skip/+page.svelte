<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, FormCancel, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import Settled from '../../../../../../../../lib/components/Settled.svelte';
	import { saved } from '../../../../../../../../lib/saved.js';

	let { data, form } = $props();
</script>

<FormFrame documentTitle="Skip this dose">
	{#snippet chrome()}
		<PageHeader title="Skip this dose" back={{ href: '/', label: 'Home' }} />
	{/snippet}
	{#if form?.errors?.form}
		<Settled message={form.errors.form} />
	{:else}
		<form method="POST" action={data.action} class="flex flex-col gap-3.5" use:enhance={saved('Dose skipped')}>
			<p>
				Skip the dose due {data.due}? It stays in your timeline as skipped and your plan does not move on.
			</p>
			<p>You cannot take this back.</p>
			<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
				<Button type="submit" variant="destructive" size="lg">Skip this dose</Button>
				<FormCancel href="/" />
			</div>
		</form>
	{/if}
</FormFrame>
