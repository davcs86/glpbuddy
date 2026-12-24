<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, FormCancel, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import WeightForm from '../../../../lib/components/WeightForm.svelte';
	import { saved } from '../../../../lib/saved.js';

	let { data, form } = $props();
</script>

<FormFrame documentTitle="Add weight" answer={form}>
	{#snippet chrome()}
		<PageHeader title="Add weight" back={{ href: '/weight', label: 'Weight' }} />
	{/snippet}
	<form method="POST" action="/weight/new" class="flex flex-col gap-3.5" novalidate use:enhance={saved('Weight added')}>
		<input type="hidden" name="idempotency-key" value={form?.key ?? data.key} />
		<WeightForm unit={data.unit} values={form?.values ?? data.values} errors={form?.errors}>
			{#snippet actions()}
				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<Button type="submit" size="lg">Save</Button>
					<FormCancel href="/weight" />
				</div>
			{/snippet}
		</WeightForm>
	</form>
</FormFrame>
