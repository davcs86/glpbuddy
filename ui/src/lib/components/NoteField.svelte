<script lang="ts">
	import { Field, Textarea } from '@hom3lab/tenant-kit-ui';

	let { id, value, error }: { id: string; value: string; error?: string } = $props();
</script>

<Field {id} label="Note" hint="Optional" {error}>
	{#snippet children(control)}
		<Textarea {...control} name="note" {value} />
	{/snippet}
</Field>
