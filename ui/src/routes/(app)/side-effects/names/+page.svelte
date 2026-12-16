<script lang="ts">
	import { enhance, type SubmitFunction } from '$app/forms';
	import { Button, Card, Field, Input, PageHeader, toast } from '@hom3lab/tenant-kit-ui';
	import { MAX_SIDE_EFFECT_TYPES } from '../../../../lib/glp.js';
	import { appName } from '../../../../lib/app.js';

	let { data, form } = $props();
	const refusal = (id: string) => (form?.id === id && form?.action !== 'add' ? form.message : undefined);
	const typedFor = (id: string, name: string) => (form?.id === id && form?.action === 'rename' ? form.name : name);

	// A change redirects back here: with JavaScript the page refreshes and says what was done.
	const after =
		(message: string): SubmitFunction =>
		() =>
		async ({ result, update }) => {
			await update();
			if (result.type === 'redirect') toast(message);
		};
	const messageOf = (action: URL) => (action.search.includes('remove') ? 'Name removed' : 'Name renamed');
</script>

<svelte:head><title>Your own names · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5">
	<PageHeader title="Your own names" back={{ href: '/side-effects', label: 'Side effects' }} />
	{#if data.names.length > 0}
		<Card.Root>
			<Card.Content class="flex flex-col divide-y">
				{#each data.names as n (n.id)}
					<form
						method="POST"
						action="?/rename"
						class="flex flex-col gap-1 py-2"
						use:enhance={(input) => after(messageOf(input.action))(input)}
					>
						<input type="hidden" name="id" value={n.id} />
						<div class="flex flex-wrap items-center gap-2">
							<div class="min-w-40 flex-1">
								<Input
									name="name"
									aria-label="Name: {n.name}"
									autocomplete="off"
									value={typedFor(n.id, n.name)}
									aria-invalid={refusal(n.id) ? 'true' : undefined}
								/>
							</div>
							<Button type="submit" variant="outline">Rename<span class="sr-only"> {n.name}</span></Button>
							<Button type="submit" variant="ghost" formaction="?/remove">
								Remove<span class="sr-only"> {n.name}</span>
							</Button>
						</div>
						{#if refusal(n.id)}
							<p role="alert" class="text-(length:--font-size-secondary-sm) font-semibold text-destructive">
								{refusal(n.id)}
							</p>
						{/if}
					</form>
				{/each}
			</Card.Content>
		</Card.Root>
	{/if}
	<form method="POST" action="?/add" class="flex flex-col gap-3.5" use:enhance={(input) => after('Name added')(input)}>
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
		<Button type="submit" disabled={data.full}>Add</Button>
	</form>
</div>
