<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, FormCancel, FormErrorSummary, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import KeptFields from '../../../../lib/components/KeptFields.svelte';
	import MassFields from '../../../../lib/components/MassFields.svelte';
	import { savedInSheet } from '../../../../lib/sheet.js';

	let { data, form } = $props();
	const values = $derived(form?.maintenance?.values ?? data.values);
	const errors: Record<string, string> = $derived(form?.maintenance?.errors ?? {});
	const summary = $derived(Object.values(errors).map((message) => ({ message })));
	const title = $derived(data.on ? 'Edit maintenance' : 'Turn on maintenance');
</script>

<FormFrame documentTitle={title}>
	{#snippet chrome()}
		<PageHeader {title} back={{ href: '/profile', label: 'Profile' }} />
	{/snippet}
	<form
		method="POST"
		action="/profile/maintenance"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={savedInSheet(data.on ? 'Maintenance saved' : 'Maintenance on')}
	>
		<FormErrorSummary errors={summary} title="Check the fields with a message." />
		<MassFields
			name="centre"
			label="Centre"
			unit={values.centreShown}
			values={values.centre}
			kept={values.centreKept}
			error={errors.centre}
		/>
		<MassFields
			name="half"
			label="Half-width"
			unit={values.halfShown}
			values={values.half}
			kept={values.halfKept}
			error={errors.half}
			hint="The band runs this far above and below the centre."
		/>
		<p>
			The weight chart will show a band instead of the distance to your goal. Nothing about your medications or
			reminders changes.
		</p>
		<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
			<Button type="submit" size="lg">{data.on ? 'Save' : 'Turn on'}</Button>
			<FormCancel href="/profile" />
		</div>
	</form>
</FormFrame>
