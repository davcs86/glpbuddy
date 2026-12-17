<script lang="ts">
	import { Alert, Button, Card, PageHeader } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../lib/app.js';

	let { data } = $props();
</script>

<svelte:head><title>Recap · {appName}</title></svelte:head>

<div class="flex flex-col gap-4.5 xl:mx-auto xl:w-230">
	<PageHeader title="Your recap" />
	{#if data.refusal}
		<Alert.Root variant="destructive"><Alert.Description>{data.refusal}</Alert.Description></Alert.Root>
	{/if}
	{#if data.enough}
		<p>{data.since}</p>
		<Card.Root>
			<Card.Content>
				<dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-3">
					{#each data.rows as row (row.label)}
						<dt class="text-muted-foreground">{row.label}</dt>
						<dd class="flex min-w-0 flex-col gap-1 wrap-anywhere">
							{#each row.lines as line, i (i)}
								<span>{line}</span>
							{/each}
						</dd>
					{/each}
				</dl>
			</Card.Content>
		</Card.Root>
		<Button href="/recap/pdf" data-sveltekit-reload class="h-auto min-h-11 self-start py-2 whitespace-normal">Download as a one-page PDF</Button>
	{:else}
		<Card.Root class="max-w-180 border-dashed">
			<Card.Content><p>Log a dose and a weight to see your recap.</p></Card.Content>
		</Card.Root>
	{/if}
</div>
