<script lang="ts">
	import { Alert, Button, Card, Checkbox, Field, Input, PageHeader, RadioGroup } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../lib/app.js';
	import { PDF_SECTIONS } from '../../../lib/exports.js';
	import { MAX_PDF_RANGE_DAYS } from '../../../lib/glp.js';

	let { data } = $props();
</script>

<svelte:head><title>Export · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:pr-50">
	<PageHeader title="Export" />
	<Card.Root>
		<Card.Header><Card.Title>A PDF for your care team</Card.Title></Card.Header>
		<Card.Content>
			<form method="GET" action="/export/pdf" data-sveltekit-reload class="flex flex-col gap-3.5">
				{#if data.pdfRefusal}
					<Alert.Root variant="destructive"><Alert.Description>{data.pdfRefusal}</Alert.Description></Alert.Root>
				{/if}
				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<Field label="From" hint={`(at most ${MAX_PDF_RANGE_DAYS} days)`}>
						{#snippet children(control)}
							<Input {...control} type="date" name="from" value={data.values.from} />
						{/snippet}
					</Field>
					<Field label="To">
						{#snippet children(control)}
							<Input {...control} type="date" name="to" value={data.values.to} />
						{/snippet}
					</Field>
				</div>
				<fieldset class="grid min-w-0 gap-1">
					<legend class="mb-2 text-(length:--font-size-secondary-sm) text-muted-foreground">Include</legend>
					{#each PDF_SECTIONS as s (s.value)}
						<Checkbox name="sections" value={s.value} checked={data.values.sections.includes(s.value)}>
							{s.label}
						</Checkbox>
					{/each}
					<Checkbox name="notes" value="1" checked={data.values.notes}>Include my notes</Checkbox>
				</fieldset>
				<Button type="submit">Download PDF</Button>
			</form>
		</Card.Content>
	</Card.Root>
	<Card.Root>
		<Card.Header><Card.Title>All your data</Card.Title></Card.Header>
		<Card.Content>
			<form method="GET" action="/export/data" data-sveltekit-reload class="flex flex-col gap-3.5">
				{#if data.dataRefusal}
					<Alert.Root variant="destructive"><Alert.Description>{data.dataRefusal}</Alert.Description></Alert.Root>
				{/if}
				<p>Everything you recorded, as files you can keep.</p>
				<RadioGroup.Root name="format" legend="Format" value={data.format}>
					<RadioGroup.Item value="json">JSON, one file</RadioGroup.Item>
					<RadioGroup.Item value="csv">CSV, one file per table in a ZIP</RadioGroup.Item>
				</RadioGroup.Root>
				<Button type="submit" variant="outline">Download my data</Button>
				<p class="text-(length:--font-size-meta) text-muted-foreground">
					This is your own copy. glpbuddy cannot load it back in.
				</p>
			</form>
		</Card.Content>
	</Card.Root>
</div>
