<script lang="ts">
	// A line about one curve, after the curve's number on the chart when there are several (the level page spec).
	let { number, text }: { number: number; text: string } = $props();
</script>

<p class="flex gap-1.5">
	{#if number}<span class="font-semibold tabular-nums" data-number>{number}</span>{/if}
	<span class="min-w-0 wrap-anywhere">{text}</span>
</p>
