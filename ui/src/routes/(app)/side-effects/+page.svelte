<script lang="ts">
	import { Button, Card, cn, PageHeader } from '@hom3lab/tenant-kit-ui';
	import EntryList from '../../../lib/components/EntryList.svelte';
	import EntryRow from '../../../lib/components/EntryRow.svelte';
	import ZoneLine from '../../../lib/components/ZoneLine.svelte';
	import { SIDE_EFFECTS_SENTENCE } from '../../../lib/sideEffects.js';
	import { appName } from '../../../lib/app.js';

	let { data } = $props();
</script>

<svelte:head><title>Side effects · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:pr-50">
	<PageHeader class="mb-0" title="Side effects">
		{#snippet actions()}
			{#if data.ever}
				<Button href="/side-effects/new" data-drawer="Log side effect">Log side effect</Button>
			{/if}
		{/snippet}
	</PageHeader>
	{#if !data.ever}
		<Card.Root class="border-dashed">
			<Card.Content class="flex flex-col gap-2">
				<p>No side effects logged yet.</p>
				<Button href="/side-effects/new" data-drawer="Log side effect">Log side effect</Button>
			</Card.Content>
		</Card.Root>
	{:else}
		<div class="flex flex-col gap-3.5">
			<nav aria-label="Range" class="flex flex-wrap gap-1 rounded-(--radius-control) bg-muted p-1">
				{#each data.ranges as r (r.value)}
					<a
						href={r.href}
						aria-current={data.range === r.value ? 'page' : undefined}
						class={cn(
							'flex min-h-11 min-w-11 flex-auto items-center justify-center rounded-(--radius-input) px-1 text-sm font-semibold whitespace-nowrap text-muted-foreground',
							data.range === r.value && 'bg-card text-foreground shadow-xs'
						)}
					>
						{r.label}
					</a>
				{/each}
			</nav>
			{#if data.counts}
				<!-- Where the width is small for the text (360 px with 200 %), the label stands over the counts. -->
				<div class="@container">
					<dl class="grid grid-cols-[auto_1fr] gap-x-4 @max-[15rem]:grid-cols-1">
						<dt class="text-muted-foreground">By effect</dt>
						<dd class="min-w-0 wrap-anywhere">{data.counts}</dd>
					</dl>
				</div>
			{/if}
			<Card.Root>
				<Card.Header><Card.Title level={2}>Entries</Card.Title></Card.Header>
				<Card.Content class="flex flex-col gap-2">
					{#if data.entries.length === 0}
						<p>No side effects in this range.</p>
					{/if}
					<EntryList>
						{#each data.entries as s (s.id)}
							<EntryRow href="/side-effects/{s.id}" title="Edit side effect" time={s.when} text={s.text} />
						{/each}
					</EntryList>
					{#if data.entries.length > 0}<ZoneLine zone={data.zone} />{/if}
					{#if data.older}
						<Button href={data.older} variant="ghost">Older</Button>
					{/if}
				</Card.Content>
			</Card.Root>
			<Button href={data.levelHref} variant="outline">See them on the estimated level</Button>
		</div>
	{/if}
	<p class="text-muted-foreground">{SIDE_EFFECTS_SENTENCE}</p>
</div>
