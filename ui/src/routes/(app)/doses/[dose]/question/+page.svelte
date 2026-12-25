<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, FormErrorSummary, FormFrame, PageHeader, RadioGroup } from '@hom3lab/tenant-kit-ui';
	import Settled from '../../../../../lib/components/Settled.svelte';
	import { summaryOf } from '../../../../../lib/errors.js';
	import { QUESTION_TITLE, saved } from '../../../../../lib/saved.js';

	let { data, form } = $props();
	const errors = $derived((form?.errors ?? {}) as Record<string, string>);
	const uid = $props.id();
	const summary = $derived(summaryOf(uid, errors));
</script>

<FormFrame documentTitle={QUESTION_TITLE}>
	{#snippet chrome()}
		<PageHeader title={QUESTION_TITLE} back={{ href: '/', label: 'Home' }} />
	{/snippet}
	{#if errors.form}
		<Settled message={errors.form} />
	{:else}
		<form
			method="POST"
			action="/doses/{data.id}/question"
			class="flex flex-col gap-3.5"
			novalidate
			use:enhance={saved('Answer saved')}
		>
			<FormErrorSummary errors={summary} />
			<RadioGroup.Root
				name="answer"
				legend="This {data.medication} dose is {data.words} than planned. What about your next doses?"
				class="wrap-anywhere"
				error={errors.answer}
			>
				<RadioGroup.Item id="{uid}-answer" value="keep" description="next dose {data.keepNext}">
					Keep my usual day ({data.usualDay})
				</RadioGroup.Item>
				<RadioGroup.Item value="count" description="next dose {data.countNext}">Count from this dose</RadioGroup.Item>
			</RadioGroup.Root>
			<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
				<Button type="submit" size="lg">Continue</Button>
				<Button href="/" variant="outline" size="lg">Decide later</Button>
			</div>
		</form>
	{/if}
</FormFrame>
