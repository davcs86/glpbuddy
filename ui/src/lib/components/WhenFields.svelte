<script lang="ts">
	import { Field, Fieldset, Input } from '@hom3lab/tenant-kit-ui';

	// When an entry was: its date and time, and one message for both, at the date.
	let { id, date, time, error }: { id: string; date: string; time: string; error?: string } = $props();
</script>

<Fieldset legend="When">
	<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
		<Field {id} label="Date" {error}>
			{#snippet children(control)}
				<Input {...control} type="date" name="date" value={date} />
			{/snippet}
		</Field>
		<Field label="Time">
			{#snippet children(control)}
				<Input {...control} type="time" name="time" value={time} />
			{/snippet}
		</Field>
	</div>
</Fieldset>
