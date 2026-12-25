<script lang="ts">
	import { cn, readerZone, zoneLine } from '@hom3lab/tenant-kit-ui';

	// Once on a page, under its times: the zone they are in, where the reader's browser is in another or, without
	// JavaScript, cannot say.
	let { zone, class: className }: { zone: string; class?: string } = $props();
	const reader = readerZone();
	const line = $derived(zoneLine(zone, reader.current));
</script>

{#snippet text()}
	<p class={cn('text-(length:--font-size-secondary) text-muted-foreground', className)}>{line}</p>
{/snippet}

{#if reader.current === undefined}
	<noscript>{@render text()}</noscript>
{:else if line}
	{@render text()}
{/if}
