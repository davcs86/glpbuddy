<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, FormCancel, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import DoseForm from '../../../../lib/components/DoseForm.svelte';
	import { savedInSheet } from '../../../../lib/sheet.js';

	let { data, form } = $props();
</script>

<FormFrame documentTitle="Log dose">
	{#snippet chrome()}
		<PageHeader title="Log dose" back={{ href: '/timeline', label: 'Timeline' }} />
	{/snippet}
	<form
		method="POST"
		action="/doses/new"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={savedInSheet('Dose logged')}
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
</FormFrame>
