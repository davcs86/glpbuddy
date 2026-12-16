<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, Collapsible, FormCancel, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import SideEffectForm from '../../../../lib/components/SideEffectForm.svelte';
	import { savedInSheet } from '../../../../lib/sheet.js';

	let { data, form } = $props();
	const action = $derived(`/side-effects/${data.id}`);
</script>

<FormFrame documentTitle="Edit side effect">
	{#snippet chrome()}
		<PageHeader title="Edit side effect" back={{ href: '/side-effects', label: 'Side effects' }} />
	{/snippet}
	<form
		method="POST"
		action="{action}?/save"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={savedInSheet('Side effect saved')}
	>
		<SideEffectForm mode="edit" own={data.own} values={form?.values ?? data.values} errors={form?.errors}>
			{#snippet actions()}
				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<Button type="submit" size="lg">Save</Button>
					<FormCancel href="/side-effects" />
				</div>
			{/snippet}
		</SideEffectForm>
	</form>
	<Collapsible.Root class="mt-4.5">
		<Collapsible.Trigger>Delete this side effect</Collapsible.Trigger>
		<Collapsible.Content>
			<form
				method="POST"
				action="{action}?/delete"
				class="flex flex-col gap-2 pb-3.5"
				use:enhance={savedInSheet('Side effect deleted')}
			>
				<p>The side effect is removed from your record.</p>
				<Button type="submit" variant="destructive">Yes, delete this side effect</Button>
			</form>
		</Collapsible.Content>
	</Collapsible.Root>
</FormFrame>
