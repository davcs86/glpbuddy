<script lang="ts">
	import { Alert, Button, Card, Checkbox, Field, Fieldset, Input, PageHeader, RadioGroup } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../lib/app.js';
	import { downloads } from '../../../lib/download.js';
	import { PDF_SECTIONS } from '../../../lib/exports.js';
	import { MAX_PDF_RANGE_DAYS } from '../../../lib/glp.js';

	let { data } = $props();
	const uid = $props.id();
	// Why a download failed, until the next one.
	let pdfFailed = $state('');
	let dataFailed = $state('');
	const pdfRefusal = $derived(pdfFailed || data.pdfRefusal);
	const dataRefusal = $derived(dataFailed || data.dataRefusal);
</script>

<svelte:head><title>Export · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:pr-50">
	<PageHeader class="mb-0" title="Export" />
	<Card.Root>
		<Card.Header><Card.Title>A PDF for your care team</Card.Title></Card.Header>
		<Card.Content>
			<form
				method="GET"
				action="/export/pdf"
				data-sveltekit-reload
				class="flex flex-col gap-3.5"
				onsubmit={downloads((sentence) => (pdfFailed = sentence))}
			>
				{#if pdfRefusal}
					<Alert.Root variant="destructive"><Alert.Description>{pdfRefusal}</Alert.Description></Alert.Root>
				{/if}
				<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] items-end gap-2">
					<Field label="From">
						{#snippet children(control)}
							<Input {...control} aria-describedby="{uid}-limit" type="date" name="from" value={data.values.from} />
						{/snippet}
					</Field>
					<Field label="To">
						{#snippet children(control)}
							<Input {...control} aria-describedby="{uid}-limit" type="date" name="to" value={data.values.to} />
						{/snippet}
					</Field>
					<p id="{uid}-limit" class="col-span-full flex items-center sm:col-span-1 sm:min-h-(--control-height)">A range of at most {MAX_PDF_RANGE_DAYS} days.</p>
				</div>
				<Fieldset legend="Include">
					{#each PDF_SECTIONS as s (s.value)}
						<Checkbox name="sections" value={s.value} checked={data.values.sections.includes(s.value)}>
							{s.label}
						</Checkbox>
					{/each}
					<Checkbox name="notes" value="1" checked={data.values.notes}>Include my notes</Checkbox>
				</Fieldset>
				<Button type="submit">Download PDF</Button>
			</form>
		</Card.Content>
	</Card.Root>
	<Card.Root>
		<Card.Header><Card.Title>All your data</Card.Title></Card.Header>
		<Card.Content>
			<form
				method="GET"
				action="/export/data"
				data-sveltekit-reload
				class="flex flex-col gap-3.5"
				onsubmit={downloads((sentence) => (dataFailed = sentence))}
			>
				{#if dataRefusal}
					<Alert.Root variant="destructive"><Alert.Description>{dataRefusal}</Alert.Description></Alert.Root>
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
