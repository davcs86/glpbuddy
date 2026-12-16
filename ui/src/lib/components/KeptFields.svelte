<script lang="ts">
	import type { Kept } from '../weight.js';

	// The stored value as typed and the text drawn for it, so a save that leaves the text alone re-sends it exactly.
	let { name, kept }: { name: string; kept: Kept | null } = $props();
</script>

{#if kept}
	<input type="hidden" name="{name}_kept_unit" value={kept.unit} />
	<input type="hidden" name="{name}_kept_value" value={kept.value} />
	<input type="hidden" name="{name}_kept_main" value={kept.main} />
	<input type="hidden" name="{name}_kept_minor" value={kept.minor} />
{/if}
