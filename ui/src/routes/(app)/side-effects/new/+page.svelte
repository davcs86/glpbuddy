<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, FormCancel, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import SideEffectForm from '../../../../lib/components/SideEffectForm.svelte';
	import { savedInSheet } from '../../../../lib/sheet.js';

	let { data, form } = $props();
</script>

<FormFrame documentTitle="Log side effect">
	{#snippet chrome()}
		<PageHeader title="Log side effect" back={{ href: '/side-effects', label: 'Side effects' }} />
	{/snippet}
	<form
		method="POST"
		action="/side-effects/new"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={(input) =>
			savedInSheet(input.formData.getAll('effect').length > 1 ? 'Side effects logged' : 'Side effect logged')(input)}
	>
		<SideEffectForm mode="log" own={data.own} values={form?.values ?? data.values} errors={form?.errors}>
			{#snippet actions()}
				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<Button type="submit" size="lg">Save</Button>
					<FormCancel href="/side-effects" />
				</div>
			{/snippet}
		</SideEffectForm>
	</form>
</FormFrame>
