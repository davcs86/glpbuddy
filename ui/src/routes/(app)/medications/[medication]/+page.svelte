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
	const title = $derived(m.custom ? 'Edit medication' : m.doseCount > 0 ? 'Archive medication' : 'Delete medication');
	const ARCHIVE = 'Its schedule ends. Its doses stay on your timeline.';
	const DELETE = 'It has no doses. Deleting it can’t be undone.';
</script>

<FormFrame documentTitle={title} answer={form}>
	{#snippet chrome()}
		<PageHeader {title} back={{ href: '/medications', label: 'Medications' }} />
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
				<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
					<Button type="submit" size="lg">Save</Button>
					<FormCancel href="/medications" />
				</div>
			</form>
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
							<p>{ARCHIVE}</p>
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
							<p>{DELETE}</p>
							<Button type="submit" variant="destructive">Yes, delete this medication</Button>
						</form>
					</Collapsible.Content>
				</Collapsible.Root>
			{/if}
		{:else}
			<p><span class="font-semibold">{m.name}</span> · {m.routeWord} · {m.unit}</p>
			{#if !m.archived}
				<div class="flex flex-wrap items-center justify-between gap-2">
					<p>Change the amount in its schedule.</p>
					<Button href="/medications/{m.id}/schedule" variant="outline" data-drawer="Schedule for {m.name}">Schedule</Button>
				</div>
			{/if}
			{#if m.archived && m.doseCount > 0}
				<FormCancel href="/medications" />
			{:else}
				<form
					method="POST"
					action="{action}?/{m.doseCount > 0 ? 'archive' : 'delete'}"
					class="flex flex-col gap-3.5"
					use:enhance={saved(m.doseCount > 0 ? 'Medication archived' : 'Medication deleted')}
				>
					<p>{m.doseCount > 0 ? ARCHIVE : DELETE}</p>
					<!-- The label of Delete does not fit into half a phone's width. -->
					<div
						class={[
							'grid gap-2',
							m.doseCount > 0
								? 'grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))]'
								: 'grid-cols-[repeat(auto-fit,minmax(min(15rem,100%),1fr))]'
						]}
					>
						{#if m.doseCount > 0}
							<Button type="submit" size="lg">Archive</Button>
						{:else}
							<Button type="submit" variant="destructive" size="lg">Yes, delete this medication</Button>
						{/if}
						<FormCancel href="/medications" />
					</div>
				</form>
			{/if}
		{/if}
	</div>
</FormFrame>
