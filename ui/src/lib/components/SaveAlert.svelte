<script lang="ts">
	import { Alert, Button } from '@hom3lab/tenant-kit-ui';
	import type { Told } from '../saved.js';

	// Beside the pressed button of a form that no FormFrame holds: a save that did not happen (DESIGN 4.3, 8.2), else the
	// form's refusal about no field, which takes the focus.
	let { told, refusal }: { told?: Told; refusal?: string } = $props();
	let alert = $state<HTMLElement | null>(null);
	$effect(() => {
		if (refusal && !told) alert?.focus();
	});
</script>

{#if told || refusal}
	<Alert.Root bind:ref={alert} variant="destructive" tabindex={-1}>
		<Alert.Description>
			{#if told}<strong>{told.title}</strong>{/if}
			{told ? told.sentence : refusal}
		</Alert.Description>
		{#if told?.offer === 'sign-in'}
			<!-- A new tab, so what was typed stays here. -->
			<Button variant="outline" href="/login" target="_blank">Sign in</Button>
		{:else if told?.offer === 'reload'}
			<Button variant="outline" onclick={() => location.reload()}>Reload</Button>
		{/if}
	</Alert.Root>
{/if}
