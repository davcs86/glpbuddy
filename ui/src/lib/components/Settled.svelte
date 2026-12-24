<script lang="ts">
	import { Alert, Button, closeDrawer, isEmbed } from '@hom3lab/tenant-kit-ui';

	// In place of a form whose dose was settled on another device: the sentence that says so, and the way out.
	let { message }: { message: string } = $props();
	const embed = isEmbed();
</script>

<div class="flex flex-col gap-3.5">
	<Alert.Root variant="destructive"><Alert.Description>{message}</Alert.Description></Alert.Root>
	{#if embed}
		<Button type="button" variant="outline" size="lg" onclick={closeDrawer}>Close</Button>
	{:else}
		<Button href="/" variant="outline" size="lg">Close</Button>
	{/if}
</div>
