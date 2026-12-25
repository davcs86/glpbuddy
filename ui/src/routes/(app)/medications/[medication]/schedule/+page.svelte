<script lang="ts">
	import { enhance } from '$app/forms';
	import {
		Alert,
		Button,
		Checkbox,
		Field,
		FormActions,
		FormCancel,
		FormErrorSummary,
		FormFrame,
		Input,
		NativeSelect,
		Page,
		PageHeader
	} from '@hom3lab/tenant-kit-ui';
	import { summaryOf } from '../../../../../lib/errors.js';
	import { saved } from '../../../../../lib/saved.js';
	import { MAX_SCHEDULE_STEPS } from '../../../../../lib/glp.js';

	let { data, form } = $props();
	const m = $derived(data.medication);
	const title = $derived(`Schedule for ${m.name}`);
	const action = $derived(`/medications/${m.id}/schedule`);
	const values = $derived(form?.values ?? data.values);
	const errors = $derived((form?.errors ?? {}) as Record<string, string>);
	const uid = $props.id();
	const summary = $derived(summaryOf(uid, errors));
	let save = $state<HTMLButtonElement | null>(null);
	let formEl = $state<HTMLFormElement>();
	$effect(() => {
		formEl?.addEventListener('keydown', enterSaves);
		return () => formEl?.removeEventListener('keydown', enterSaves);
	});
	// Enter in a field saves, as it would without "Add a step" coming first in the form.
	function enterSaves(e: KeyboardEvent) {
		if (e.key !== 'Enter' || !(e.target instanceof HTMLInputElement) || !save) return;
		e.preventDefault();
		save.form?.requestSubmit(save);
	}
</script>

<FormFrame documentTitle={title} answer={form}>
	{#snippet chrome()}
		<PageHeader {title} back={{ href: '/medications', label: 'Medications' }} />
	{/snippet}
	<div class="flex flex-col gap-3.5">
		{#if data.paused}
			<Alert.Root><Alert.Description>Paused</Alert.Description></Alert.Root>
		{/if}
		<form
			method="POST"
			action="{action}?/save"
			class="flex flex-col gap-3.5"
			novalidate
			bind:this={formEl}
			use:enhance={saved('Schedule saved')}
		>
			<FormErrorSummary errors={summary} />
			<Page.Columns>
				<Page.Main>
					<Field id="{uid}-interval" label="Every (days)" error={errors.interval}>
						{#snippet children(control)}
							<Input {...control} name="interval" inputmode="numeric" autocomplete="off" value={values.interval} />
						{/snippet}
					</Field>
					<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
						<Field id="{uid}-start" label="Starting" error={errors.start}>
							{#snippet children(control)}
								<Input {...control} type="date" name="start" value={values.start} />
							{/snippet}
						</Field>
						<Field id="{uid}-time" label="At" hint={data.zone} error={errors.time}>
							{#snippet children(control)}
								<Input {...control} type="time" name="time" value={values.time} />
							{/snippet}
						</Field>
					</div>
					<fieldset class="grid min-w-0 gap-3.5">
						<legend class="mb-2 font-semibold">Dose plan — what your prescriber told you</legend>
						<p class="text-muted-foreground">glpbuddy follows the plan you enter. It does not suggest doses.</p>
						<input type="hidden" name="steps" value={values.steps.length} />
						{#each values.steps as s, i (i)}
							<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] items-end gap-2">
								<Field id="{uid}-amount_{i}" label="Step {i + 1} ({m.unit})" error={errors[`amount_${i}`]}>
									{#snippet children(control)}
										<Input {...control} name="amount_{i}" inputmode="decimal" autocomplete="off" value={s.amount} />
									{/snippet}
								</Field>
								{#if i < values.steps.length - 1}
									<Field id="{uid}-doses_{i}" label="Step {i + 1}, doses" error={errors[`doses_${i}`]}>
										{#snippet children(control)}
											<Input {...control} name="doses_{i}" inputmode="numeric" autocomplete="off" value={s.doses} />
										{/snippet}
									</Field>
								{:else}
									<p class="flex min-h-(--control-height) items-center text-muted-foreground">from then on</p>
								{/if}
							</div>
						{/each}
						{#if values.steps.length < MAX_SCHEDULE_STEPS}
							<Button type="submit" name="intent" value="add_step" variant="outline">Add a step</Button>
						{/if}
						<p class="text-muted-foreground">A step counts doses you logged; a skipped dose does not use one up.</p>
					</fieldset>
				</Page.Main>
				<Page.Aside>
					<fieldset class="grid min-w-0 gap-3.5">
						<legend class="mb-2 font-semibold">Where you are</legend>
						<p class="text-muted-foreground">Set this if you started before using glpbuddy or changed the plan.</p>
						<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
							<Field label="Step">
								{#snippet children(control)}
									<NativeSelect {...control} name="step" value={values.step}>
										{#each values.steps as _, i (i)}
											<option value={String(i + 1)}>Step {i + 1}</option>
										{/each}
									</NativeSelect>
								{/snippet}
							</Field>
							<Field id="{uid}-taken" label="Of its doses already taken" error={errors.taken}>
								{#snippet children(control)}
									<Input {...control} name="taken" inputmode="numeric" autocomplete="off" value={values.taken} />
								{/snippet}
							</Field>
						</div>
					</fieldset>
					<fieldset class="grid min-w-0 gap-1">
						<legend class="mb-2 font-semibold">Remind me</legend>
						<Checkbox name="remind" checked={values.remind}>When a dose is due</Checkbox>
						<Field
							id="{uid}-second"
							label="Again after, in hours, if I haven’t logged it"
							hint="Optional"
							error={errors.second}
						>
							{#snippet children(control)}
								<Input {...control} name="second" inputmode="numeric" autocomplete="off" value={values.second} />
							{/snippet}
						</Field>
					</fieldset>
					{#if data.saved}
						<section class="flex flex-col gap-1" aria-labelledby="coming-up">
							<h2 id="coming-up" class="font-semibold">Coming up</h2>
							{#if data.comingUp.length > 0}
								<p>{data.comingUp.join(' · ')}</p>
							{/if}
							<p class="text-muted-foreground">{data.position}</p>
						</section>
						<p class="text-muted-foreground">Saving changes future doses only.</p>
					{/if}
				</Page.Aside>
				<FormActions>
					<Button type="submit" size="lg" bind:ref={save}>Save</Button>
					<FormCancel href="/medications" />
				</FormActions>
			</Page.Columns>
		</form>
		{#if data.saved}
			<form
				method="POST"
				action="{action}?/{data.paused ? 'resume' : 'pause'}"
				class="flex flex-col gap-2 pb-3.5"
				use:enhance={saved(data.paused ? 'Schedule resumed' : 'Schedule paused')}
			>
				<Button type="submit" variant="outline">
					{data.paused ? 'Resume this schedule' : 'Pause this schedule'}
				</Button>
			</form>
		{/if}
	</div>
</FormFrame>
