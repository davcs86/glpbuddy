<script lang="ts">
	import { Field, Fieldset, Input } from '@hom3lab/tenant-kit-ui';
	import type { When } from '../dates.js';
	import ZoneLine from './ZoneLine.svelte';

	// When an entry was: its date and time, and one message for both, at the date.
	let { id, when, error }: { id: string; when: When; error?: string } = $props();
</script>

<Fieldset legend="When">
	<input type="hidden" name="when_zone" value={when.zone} />
	<input type="hidden" name="when_at" value={when.at} />
	<!-- min-w-0: at 200 % text the browser's own date field is wider than a phone, and the fieldset grew with it. -->
	<div class="grid min-w-0 grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
		<Field {id} label="Date" {error}>
			{#snippet children(control)}
				<Input {...control} type="date" name="date" value={when.date} />
			{/snippet}
		</Field>
		<Field label="Time">
			{#snippet children(control)}
				<Input {...control} type="time" name="time" value={when.time} />
			{/snippet}
		</Field>
	</div>
	<ZoneLine zone={when.zone} class="mt-1.5" />
</Fieldset>
