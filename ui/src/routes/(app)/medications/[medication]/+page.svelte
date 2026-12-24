<script lang="ts">
	import { enhance } from '$app/forms';
	import {
		Button,
		Collapsible,
		Field,
		FormCancel,
		FormErrorSummary,
		FormFrame,
		Input,
		PageHeader
	} from '@hom3lab/tenant-kit-ui';
	import { summaryOf } from '../../../../lib/errors.js';
	import { saved } from '../../../../lib/saved.js';

	let { data, form } = $props();
	const uid = $props.id();
	const m = $derived(data.medication);
	const action = $derived(`/medications/${m.id}`);
	const values = $derived(
		(form && 'values' in form ? form.values : undefined) ?? {
			name: m.name,
			halfLife: m.halfLife,
			timeToPeak: m.timeToPeak
		}
	);
	const errors = $derived(((form?.errors ?? {}) as Record<string, string>));
</script>

<FormFrame documentTitle="Edit medication" answer={form}>
	{#snippet chrome()}
		<PageHeader title="Edit medication" back={{ href: '/medications', label: 'Medications' }} />
	{/snippet}
	<div class="flex flex-col gap-3.5">
		{#if m.custom}
			<form
				method="POST"
				action="{action}?/save"
				class="flex flex-col gap-3.5"
				novalidate
				use:enhance={saved('Medication saved')}
			>
				<FormErrorSummary errors={summaryOf(uid, errors)} />
				<p class="text-muted-foreground">{m.routeWord} · {m.unit}</p>
				<Field id="{uid}-name" label="Name" error={errors.name}>
					{#snippet children(control)}
						<Input {...control} name="name" autocomplete="off" value={values.name} />
					{/snippet}
				</Field>
				<Field id="{uid}-halfLife" label="Half-life, in hours" hint="Optional" error={errors.halfLife}>
					{#snippet children(control)}
						<Input {...control} name="half_life" inputmode="decimal" autocomplete="off" value={values.halfLife} />
					{/snippet}
				</Field>
				<Field id="{uid}-timeToPeak" label="Time to peak, in hours" hint="Optional" error={errors.timeToPeak}>
					{#snippet children(control)}
						<Input {...control} name="time_to_peak" inputmode="decimal" autocomplete="off" value={values.timeToPeak} />
					{/snippet}
				</Field>
				<p class="text-muted-foreground">
					Leave these empty and everything works except the estimated level.
				</p>
				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<Button type="submit" size="lg">Save</Button>
					<FormCancel href="/medications" />
				</div>
			</form>
		{:else}
			<p><span class="font-semibold">{m.name}</span> · {m.routeWord} · {m.unit}</p>
		{/if}
		{#if !m.archived && m.doseCount > 0}
			<Collapsible.Root>
				<Collapsible.Trigger>Archive this medication</Collapsible.Trigger>
				<Collapsible.Content>
					<form
						method="POST"
						action="{action}?/archive"
						class="flex flex-col gap-2 pb-3.5"
						use:enhance={saved('Medication archived')}
					>
						<p>Its schedule ends. Its doses stay on your timeline.</p>
						<Button type="submit" variant="outline">Archive</Button>
					</form>
				</Collapsible.Content>
			</Collapsible.Root>
		{:else if m.doseCount === 0}
			<Collapsible.Root>
				<Collapsible.Trigger>Delete this medication</Collapsible.Trigger>
				<Collapsible.Content>
					<form
						method="POST"
						action="{action}?/delete"
						class="flex flex-col gap-2 pb-3.5"
						use:enhance={saved('Medication deleted')}
					>
						<p>It has no doses. Deleting it can’t be undone.</p>
						<Button type="submit" variant="destructive">Yes, delete this medication</Button>
					</form>
				</Collapsible.Content>
			</Collapsible.Root>
		{/if}
		{#if !m.custom}
			<FormCancel href="/medications" />
		{/if}
	</div>
</FormFrame>
