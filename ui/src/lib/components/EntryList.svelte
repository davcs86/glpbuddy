<script lang="ts">
	import type { Snippet } from 'svelte';

	// The rows of one list of entries (EntryRow) in a Card.Content, whose padding they run into; the grid gives every
	// row the widest time’s column. Where the width is small for the text (320 px, or 200 %), the time stands over it.
	let { children }: { children: Snippet } = $props();
</script>

<div class="@container">
	<div class="grid grid-cols-[auto_minmax(0,1fr)_auto] gap-x-3 divide-y @max-[18rem]:grid-cols-[minmax(0,1fr)_auto]">
		{@render children()}
	</div>
</div>
