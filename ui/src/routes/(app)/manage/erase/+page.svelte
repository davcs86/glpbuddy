<script lang="ts">
	import { Alert, Button, Card, PageHeader } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../../lib/app.js';

	let { data } = $props();
</script>

<svelte:head><title>Erase a record · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:pr-50">
	<PageHeader class="mb-0" title="Erase a record" />
	{#if data.erased}
		<Alert.Root><Alert.Description>Erased.</Alert.Description></Alert.Root>
	{/if}
	<p>
		You can erase what a disabled person recorded without seeing it. You will not see what it held, how much there
		was, or when it was written.
	</p>
	<Card.Root>
		<Card.Header><Card.Title>Disabled people</Card.Title></Card.Header>
		<Card.Content class="flex flex-col gap-2">
			{#each data.people as p (p.id)}
				<div class="flex flex-wrap items-center justify-between gap-2">
					<span class="font-mono">{p.username}</span>
					<Button href="/manage/erase/{p.id}" variant="secondary" aria-label="Erase {p.username}'s record">
						Erase…
					</Button>
				</div>
			{:else}
				<p>No one is disabled.</p>
			{/each}
		</Card.Content>
	</Card.Root>
</div>
