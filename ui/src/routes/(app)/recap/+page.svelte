<script lang="ts">
	import { Alert, Button, Card, PageHeader } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../lib/app.js';
	import { download } from '../../../lib/download.js';

	let { data } = $props();
	// Why the download failed, until the next one.
	let failed = $state('');
	const refusal = $derived(failed || data.refusal);

	function save(event: MouseEvent & { currentTarget: HTMLElement }) {
		if (event.ctrlKey || event.metaKey || event.shiftKey) return;
		event.preventDefault();
		void download('/recap/pdf', event.currentTarget, (sentence) => (failed = sentence));
	}
</script>

<svelte:head><title>Recap · {appName}</title></svelte:head>

<div class="flex flex-col gap-4.5 xl:mx-auto xl:w-230">
	<PageHeader class="mb-0" title="Your recap" />
	{#if refusal}
		<Alert.Root variant="destructive"><Alert.Description>{refusal}</Alert.Description></Alert.Root>
	{/if}
	{#if data.enough}
		<p>{data.since}</p>
		<Card.Root>
			<Card.Content class="@container">
				<!-- Where the width is small for the text (360 px with 200 %), the label stands over its value. -->
				<dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-3 @max-[15rem]:grid-cols-1">
					{#each data.rows as row (row.label)}
						<div class="col-span-full grid grid-cols-subgrid">
							<dt class="text-muted-foreground">{row.label}</dt>
							<dd class="flex min-w-0 flex-col gap-1 wrap-anywhere">
								{#each row.lines as line, i (i)}
									<span>{line}</span>
								{/each}
							</dd>
						</div>
					{/each}
				</dl>
			</Card.Content>
		</Card.Root>
		<Button
			href="/recap/pdf"
			data-sveltekit-reload
			class="self-start"
			onclick={save}>Download as a one-page PDF</Button
		>
	{:else}
		<Card.Root class="max-w-180 border-dashed">
			<Card.Content class="flex flex-col gap-2">
				<p>Log a dose and a weight to see your recap.</p>
				<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
					{#if data.canLog}
						<Button href="/doses/new" data-drawer="Log dose">Log dose</Button>
					{:else}
						<Button href="/medications/new" data-drawer="Add medication">Add medication</Button>
					{/if}
					<Button href="/weight/new" variant="outline" data-drawer="Add weight">Add weight</Button>
				</div>
			</Card.Content>
		</Card.Root>
	{/if}
</div>
