<script lang="ts">
	import type { Component } from 'svelte';
	import { page } from '$app/state';
	import { FormSheet } from '@hom3lab/tenant-kit-ui';
	import { answerFor, openSheet, refreshStale } from '../sheet.js';
	import NewMedication from '../../routes/(app)/medications/new/+page.svelte';
	import EditMedication from '../../routes/(app)/medications/[medication]/+page.svelte';
	import NewDose from '../../routes/(app)/doses/new/+page.svelte';
	import EditDose from '../../routes/(app)/doses/[dose]/+page.svelte';
	import Question from '../../routes/(app)/doses/[dose]/question/+page.svelte';
	import Schedule from '../../routes/(app)/medications/[medication]/schedule/+page.svelte';
	import NewWeight from '../../routes/(app)/weight/new/+page.svelte';
	import EditWeight from '../../routes/(app)/weight/[entry]/+page.svelte';
	import NewSideEffect from '../../routes/(app)/side-effects/new/+page.svelte';
	import EditSideEffect from '../../routes/(app)/side-effects/[entry]/+page.svelte';
	import NewIntake from '../../routes/(app)/intake/new/+page.svelte';
	import EditIntake from '../../routes/(app)/intake/[entry]/+page.svelte';
	import Maintenance from '../../routes/(app)/profile/maintenance/+page.svelte';
	import MaintenanceOff from '../../routes/(app)/profile/maintenance/off/+page.svelte';
	import Skip from '../../routes/(app)/medications/[medication]/schedule/occurrences/[occurrence]/skip/+page.svelte';

	// The record form a page opened with inSheet, drawn over it; a fixed path wins over a parameter.
	const forms: [RegExp, Component<any>][] = [
		[/^\/medications\/new$/, NewMedication],
		[/^\/medications\/[^/]+\/schedule$/, Schedule],
		[/^\/medications\/[^/]+\/schedule\/occurrences\/[^/]+\/skip$/, Skip],
		[/^\/doses\/[^/]+\/question$/, Question],
		[/^\/medications\/[^/]+$/, EditMedication],
		[/^\/doses\/new$/, NewDose],
		[/^\/doses\/[^/]+$/, EditDose],
		[/^\/weight\/new$/, NewWeight],
		[/^\/weight\/[^/]+$/, EditWeight],
		[/^\/side-effects\/new$/, NewSideEffect],
		[/^\/side-effects\/[^/]+$/, EditSideEffect],
		[/^\/intake\/new$/, NewIntake],
		[/^\/intake\/[^/]+$/, EditIntake],
		[/^\/profile\/maintenance$/, Maintenance],
		[/^\/profile\/maintenance\/off$/, MaintenanceOff]
	];

	const open = $derived(openSheet());
	const Form = $derived(open ? forms.find(([re]) => re.test(open.href))?.[1] : undefined);
	$effect(() => {
		if (!open) refreshStale();
	});
</script>

{#if open && Form}
	<FormSheet title={open.title} open onClose={() => history.back()}>
		<Form data={open.data} form={answerFor(page.form)} />
	</FormSheet>
{/if}
