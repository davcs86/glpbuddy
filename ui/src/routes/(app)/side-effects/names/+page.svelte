<script lang="ts">
	import { enhance, type SubmitFunction } from '$app/forms';
	import { Button, Card, Field, Input, PageHeader, saveFailure } from '@hom3lab/tenant-kit-ui';
	import { MAX_SIDE_EFFECT_TYPES } from '../../../../lib/glp.js';
	import SaveAlert from '../../../../lib/components/SaveAlert.svelte';
	import { savedOnPage, type Told } from '../../../../lib/saved.js';
	import { appName } from '../../../../lib/app.js';

	let { data, form } = $props();
	const refusal = (id: string) => (form?.id === id && form?.action !== 'add' ? form.message : undefined);
	const typedFor = (id: string, name: string) => (form?.id === id && form?.action === 'rename' ? form.name : name);

	/** The press that failed last: the id of its name, or 'add'. */
	let failed = $state.raw<{ at: string; told?: Told }>();
	const toldAt = (at: string) => (failed?.at === at ? failed.told : undefined);
	const tell = (at: string) => (told?: Told) => {
		failed = { at, told };
	};

	const change =
		(n: { id: string; name: string }): SubmitFunction =>
		(input) =>
			input.action.search.includes('remove')
				? savedOnPage({
						tell: tell(n.id),
						message: 'Name removed',
						undo: () => ({ action: '/side-effects/names?/add', data: { name: n.name } }),
						again: true
					})(input)
				: savedOnPage({ tell: tell(n.id), message: 'Name renamed' })(input);

	// A name that was added leaves the field, which is ready for the next one; what was typed since stays.
	const add: SubmitFunction = async (input) => {
		const field = input.formElement.elements.namedItem('name') as HTMLInputElement;
		const sent = field.value;
		const saved = await savedOnPage({ tell: tell('add'), message: 'Name added', again: true })(input);
		return async (answer) => {
			await saved?.(answer);
			if (answer.result.type !== 'redirect' || saveFailure(answer.result, true)) return;
			if (field.value === sent) field.value = '';
			if (document.activeElement === document.body || input.formElement.contains(document.activeElement)) field.focus();
		};
	};
</script>

<svelte:head><title>Your own names · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:pr-50">
	<PageHeader class="mb-0" title="Your own names" back={{ href: '/side-effects', label: 'Side effects' }} />
	{#if data.names.length === 0}
		<Card.Root class="border-dashed">
			<Card.Content><p>No names of your own yet.</p></Card.Content>
		</Card.Root>
	{:else}
		<Card.Root>
			<Card.Content class="flex flex-col divide-y">
				{#each data.names as n (n.id)}
					<form
						method="POST"
						action="?/rename"
						class="flex flex-col gap-2 py-3.5 first:pt-0 last:pb-0"
						use:enhance={change(n)}
					>
						<input type="hidden" name="id" value={n.id} />
						<div class="flex items-center gap-2">
							<div class="min-w-0 flex-1">
								<Input
									name="name"
									aria-label="Name: {n.name}"
									autocomplete="off"
									value={typedFor(n.id, n.name)}
									aria-invalid={refusal(n.id) ? 'true' : undefined}
								/>
							</div>
							<Button type="submit" variant="outline">Rename<span class="sr-only"> {n.name}</span></Button>
						</div>
						{#if refusal(n.id)}
							<p role="alert" class="text-(length:--font-size-secondary-sm) font-semibold text-destructive">
								{refusal(n.id)}
							</p>
						{/if}
						<Button type="submit" variant="outline" class="self-start" formaction="?/remove">
							Remove<span class="sr-only"> {n.name}</span>
						</Button>
						<SaveAlert told={toldAt(n.id)} />
					</form>
				{/each}
			</Card.Content>
		</Card.Root>
	{/if}
	<form method="POST" action="?/add" class="flex flex-col gap-3.5" use:enhance={add}>
		<Field
			label="New name"
			hint={data.full ? `You can have up to ${MAX_SIDE_EFFECT_TYPES} names of your own.` : undefined}
			error={form?.action === 'add' ? form.message : undefined}
		>
			{#snippet children(control)}
				<Input
					{...control}
					name="name"
					autocomplete="off"
					value={form?.action === 'add' ? form.name : ''}
				/>
			{/snippet}
		</Field>
		<SaveAlert told={toldAt('add')} />
		<Button type="submit" disabled={data.full}>Add</Button>
	</form>
</div>
