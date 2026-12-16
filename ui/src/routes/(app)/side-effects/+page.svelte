<script lang="ts">
	import { Button, Card, cn, PageHeader } from '@hom3lab/tenant-kit-ui';
	import RecordSheet from '../../../lib/components/RecordSheet.svelte';
	import { inSheet } from '../../../lib/sheet.js';
	import { SIDE_EFFECTS_SENTENCE } from '../../../lib/sideEffects.js';
	import { appName } from '../../../lib/app.js';

	let { data } = $props();
</script>

<svelte:head><title>Side effects · {appName}</title></svelte:head>

<div class="flex flex-col gap-4.5 xl:mx-auto xl:w-230">
	<PageHeader title="Side effects">
		{#snippet actions()}
			{#if data.ever}
				<Button href="/side-effects/new" data-drawer="Log side effect" onclick={inSheet}>Log side effect</Button>
			{/if}
		{/snippet}
	</PageHeader>
	{#if !data.ever}
		<Card.Root class="max-w-180 border-dashed">
			<Card.Content class="flex flex-col gap-2">
				<p>No side effects logged yet.</p>
				<Button href="/side-effects/new" data-drawer="Log side effect" onclick={inSheet}>Log side effect</Button>
			</Card.Content>
		</Card.Root>
	{:else}
		<div class="flex max-w-180 flex-col gap-3.5">
			<nav aria-label="Range" class="flex flex-wrap gap-1 rounded-(--radius-control) bg-muted p-1">
				{#each data.ranges as r (r.value)}
					<a
						href={r.href}
						aria-current={data.range === r.value ? 'page' : undefined}
						class={cn(
							'flex min-h-11 flex-1 items-center justify-center rounded-(--radius-input) px-2 text-center text-sm font-semibold text-muted-foreground',
							data.range === r.value && 'bg-card text-foreground shadow-xs'
						)}
					>
						{r.label}
					</a>
				{/each}
			</nav>
			{#if data.counts}
				<dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1">
					<dt class="text-muted-foreground">By effect</dt>
					<dd class="min-w-0 wrap-anywhere">{data.counts}</dd>
				</dl>
			{/if}
			<Card.Root>
				<Card.Header><Card.Title level={2}>Entries</Card.Title></Card.Header>
				<Card.Content class="flex flex-col gap-2">
					{#if data.entries.length === 0}
						<p>No side effects in this range.</p>
					{/if}
					<div class="flex flex-col divide-y">
						{#each data.entries as s (s.id)}
							<a
								href="/side-effects/{s.id}"
								data-drawer="Edit side effect"
								onclick={inSheet}
								class="flex min-h-14 flex-wrap items-center gap-x-3 py-2 wrap-anywhere hover:underline"
							>
								<span class="tabular-nums text-muted-foreground">{s.when} ·</span>
								<span>{s.text}</span>
							</a>
						{/each}
					</div>
					{#if data.older}
						<Button href={data.older} variant="ghost">Older</Button>
					{/if}
				</Card.Content>
			</Card.Root>
			<Button href={data.levelHref} variant="outline" class="h-auto min-h-11 py-2 whitespace-normal">See them on the estimated level</Button>
		</div>
	{/if}
	<p class="max-w-180 text-muted-foreground">{SIDE_EFFECTS_SENTENCE}</p>
</div>

<RecordSheet />
