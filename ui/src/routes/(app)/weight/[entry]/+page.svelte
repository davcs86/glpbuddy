<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, Collapsible, FormCancel, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import WeightForm from '../../../../lib/components/WeightForm.svelte';
	import { savedInSheet } from '../../../../lib/sheet.js';

	let { data, form } = $props();
	const action = $derived(`/weight/${data.id}`);
</script>

<FormFrame documentTitle="Edit weight">
	{#snippet chrome()}
		<PageHeader title="Edit weight" back={{ href: '/weight', label: 'Weight' }} />
	{/snippet}
	<form
		method="POST"
		action="{action}?/save"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={savedInSheet('Weight saved')}
	>
		<WeightForm unit={data.unit} values={form?.values ?? data.values} errors={form?.errors}>
			{#snippet actions()}
				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<Button type="submit" size="lg">Save</Button>
					<FormCancel href="/weight" />
				</div>
			{/snippet}
		</WeightForm>
	</form>
	<Collapsible.Root class="mt-4.5">
		<Collapsible.Trigger>Delete this weight</Collapsible.Trigger>
		<Collapsible.Content>
			<form
				method="POST"
				action="{action}?/delete"
				class="flex flex-col gap-2 pb-3.5"
				use:enhance={savedInSheet('Weight deleted')}
			>
				<p>The weight is removed from your record.</p>
				<Button type="submit" variant="destructive">Yes, delete this weight</Button>
			</form>
		</Collapsible.Content>
	</Collapsible.Root>
</FormFrame>
