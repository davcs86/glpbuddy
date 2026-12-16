<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, Collapsible, FormCancel, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import IntakeForm from '../../../../lib/components/IntakeForm.svelte';
	import { savedInSheet } from '../../../../lib/sheet.js';

	let { data, form } = $props();
	const action = $derived(`/intake/${data.id}`);
	const title = $derived(`Edit ${data.kind}`);
</script>

<FormFrame documentTitle={title}>
	{#snippet chrome()}
		<PageHeader {title} back={{ href: '/intake', label: 'Intake' }} />
	{/snippet}
	<form
		method="POST"
		action="{action}?/save"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={savedInSheet(`${data.label} saved`)}
	>
		<IntakeForm kind={data.kind} unit={data.unit} values={form?.values ?? data.values} errors={form?.errors}>
			{#snippet actions()}
				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<Button type="submit" size="lg">Save</Button>
					<FormCancel href="/intake" />
				</div>
			{/snippet}
		</IntakeForm>
	</form>
	<Collapsible.Root class="mt-4.5">
		<Collapsible.Trigger>Delete this entry</Collapsible.Trigger>
		<Collapsible.Content>
			<form
				method="POST"
				action="{action}?/delete"
				class="flex flex-col gap-2 pb-3.5"
				use:enhance={savedInSheet(`${data.label} deleted`)}
			>
				<p>The entry is removed from your record.</p>
				<Button type="submit" variant="destructive">Yes, delete this entry</Button>
			</form>
		</Collapsible.Content>
	</Collapsible.Root>
</FormFrame>
