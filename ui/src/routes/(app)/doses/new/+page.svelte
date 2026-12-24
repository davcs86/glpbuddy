<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, FormActions, FormCancel, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import DoseForm from '../../../../lib/components/DoseForm.svelte';
	import { doseLogged } from '../../../../lib/saved.js';

	let { data, form } = $props();
</script>

<FormFrame documentTitle="Log dose" answer={form}>
	{#snippet chrome()}
		<PageHeader title="Log dose" back={{ href: '/timeline', label: 'Timeline' }} />
	{/snippet}
	<form
		method="POST"
		action="/doses/new"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={doseLogged()}
	>
		<input type="hidden" name="idempotency-key" value={form?.key ?? data.key} />
		<DoseForm
			medications={data.medications}
			lastDoses={data.lastDoses}
			sites={data.sites}
			matches={data.matches}
			values={form?.values ?? data.values}
			errors={form?.errors}
		>
			{#snippet actions()}
				<FormActions>
					<Button type="submit" size="lg">Save</Button>
					<FormCancel href="/timeline" />
				</FormActions>
			{/snippet}
		</DoseForm>
	</form>
</FormFrame>
