<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, FormErrorSummary, FormFrame, PageHeader, RadioGroup } from '@hom3lab/tenant-kit-ui';
	import Settled from '../../../../../lib/components/Settled.svelte';
	import { savedInSheet, QUESTION_TITLE } from '../../../../../lib/sheet.js';

	let { data, form } = $props();
	const errors = $derived((form?.errors ?? {}) as Record<string, string>);
	const summary = $derived(Object.values(errors).map((message) => ({ message })));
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
			use:enhance={savedInSheet('Answer saved')}
		>
			<FormErrorSummary errors={summary} title="Check the fields with a message." />
			<RadioGroup.Root
				name="answer"
				legend="This dose is {data.words} than planned. What about your next doses?"
			>
				<RadioGroup.Item value="keep" description="next dose {data.keepNext}">
					Keep my usual day ({data.usualDay})
				</RadioGroup.Item>
				<RadioGroup.Item value="count" description="next dose {data.countNext}">Count from this dose</RadioGroup.Item>
			</RadioGroup.Root>
			{#if errors.answer}
				<p class="text-(length:--font-size-secondary-sm) font-semibold text-destructive">{errors.answer}</p>
			{/if}
			<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
				<Button type="submit" size="lg">Continue</Button>
				<Button href="/" variant="outline" size="lg">Decide later</Button>
			</div>
		</form>
	{/if}
</FormFrame>
