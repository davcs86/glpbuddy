<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, Collapsible, FormCancel, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import DoseForm from '../../../../lib/components/DoseForm.svelte';
	import { savedInSheet } from '../../../../lib/sheet.js';

	let { data, form } = $props();
	const action = $derived(`/doses/${data.id}`);
</script>

<FormFrame documentTitle="Edit dose">
	{#snippet chrome()}
		<PageHeader title="Edit dose" back={{ href: '/timeline', label: 'Timeline' }} />
	{/snippet}
	<form
		method="POST"
		action="{action}?/save"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={savedInSheet('Dose saved')}
	>
		<DoseForm
			medications={data.medications}
			sites={data.sites}
			matches={data.matches}
			values={form?.values ?? data.values}
			errors={form?.errors}
		>
			{#snippet actions()}
				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<Button type="submit" size="lg">Save</Button>
					<FormCancel href="/timeline" />
				</div>
			{/snippet}
		</DoseForm>
	</form>
	<Collapsible.Root class="mt-4.5">
		<Collapsible.Trigger>Delete this dose</Collapsible.Trigger>
		<Collapsible.Content>
			<form
				method="POST"
				action="{action}?/delete"
				class="flex flex-col gap-2 pb-3.5"
				use:enhance={savedInSheet('Dose deleted')}
			>
				<p>The dose is removed from your record.</p>
				<Button type="submit" variant="destructive">Yes, delete this dose</Button>
			</form>
		</Collapsible.Content>
	</Collapsible.Root>
</FormFrame>
