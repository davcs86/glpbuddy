<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Button } from '@hom3lab/tenant-kit-ui';

	// Filters in the address: a tick or a choice shows its result at once, and focus and scroll stay. Only without
	// JavaScript is there a button.
	let { children }: { children: Snippet } = $props();
</script>

<form
	method="GET"
	class="flex flex-col gap-2"
	data-sveltekit-reset="false"
	onchange={(event) => event.currentTarget.requestSubmit()}
>
	{@render children()}
	<noscript>
		<Button type="submit" variant="outline" class="w-full">Show</Button>
	</noscript>
</form>
