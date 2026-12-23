<script lang="ts">
	import type { Snippet } from 'svelte';

	// The rows of one list of entries (EntryRow) in a Card.Content, whose padding they run into; the grid gives every
	// row the widest time’s column.
	let { children }: { children: Snippet } = $props();
</script>

<div class="grid grid-cols-[auto_minmax(0,1fr)_auto] gap-x-3 divide-y">{@render children()}</div>
