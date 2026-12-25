<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, FormCancel, FormErrorSummary, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import MassFields from '../../../../lib/components/MassFields.svelte';
	import { summaryOf } from '../../../../lib/errors.js';
	import { saved } from '../../../../lib/saved.js';

	let { data, form } = $props();
	const values = $derived(form?.maintenance?.values ?? data.values);
	const errors: Record<string, string> = $derived(form?.maintenance?.errors ?? {});
	const uid = $props.id();
	const summary = $derived(summaryOf(uid, errors));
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
		use:enhance={saved(data.on ? 'Maintenance saved' : 'Maintenance on')}
	>
		<FormErrorSummary errors={summary} />
		<MassFields
			id="{uid}-centre"
			name="centre"
			label="Centre"
			unit={values.centreShown}
			values={values.centre}
			kept={values.centreKept}
			error={errors.centre}
		/>
		<MassFields
			id="{uid}-half"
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
		<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
			<Button type="submit" size="lg">{data.on ? 'Save' : 'Turn on'}</Button>
			<FormCancel href="/profile" />
		</div>
	</form>
</FormFrame>
