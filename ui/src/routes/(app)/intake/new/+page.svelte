<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, FormCancel, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import IntakeForm from '../../../../lib/components/IntakeForm.svelte';
	import { saved } from '../../../../lib/saved.js';

	let { data, form } = $props();
	const title = $derived(`Add ${data.kind}`);
</script>

<FormFrame documentTitle={title} answer={form}>
	{#snippet chrome()}
		<PageHeader {title} back={{ href: '/intake', label: 'Intake' }} />
	{/snippet}
	<form
		method="POST"
		action="/intake/new?kind={data.kind}"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={saved(`${data.label} added`)}
	>
		<input type="hidden" name="idempotency-key" value={form?.key ?? data.key} />
		<IntakeForm kind={data.kind} unit={data.unit} values={form?.values ?? data.values} errors={form?.errors}>
			{#snippet actions()}
				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<Button type="submit" size="lg">Save</Button>
					<FormCancel href="/intake" />
				</div>
			{/snippet}
		</IntakeForm>
	</form>
</FormFrame>
