<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, FormCancel, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import SideEffectForm from '../../../../lib/components/SideEffectForm.svelte';
	import { saved } from '../../../../lib/saved.js';

	let { data, form } = $props();
</script>

<FormFrame documentTitle="Log side effect" answer={form}>
	{#snippet chrome()}
		<PageHeader title="Log side effect" back={{ href: '/side-effects', label: 'Side effects' }} />
	{/snippet}
	<form
		method="POST"
		action="/side-effects/new"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={(input) =>
			saved(input.formData.getAll('effect').length > 1 ? 'Side effects logged' : 'Side effect logged')(input)}
	>
		<input type="hidden" name="idempotency-key" value={form?.key ?? data.key} />
		<SideEffectForm mode="log" own={data.own} values={form?.values ?? data.values} errors={form?.errors}>
			{#snippet actions()}
				<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
					<Button type="submit" size="lg">Save</Button>
					<FormCancel href="/side-effects" />
				</div>
			{/snippet}
		</SideEffectForm>
	</form>
</FormFrame>
