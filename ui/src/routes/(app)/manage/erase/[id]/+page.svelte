<script lang="ts">
	import { Button, Field, Input, PageHeader } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../../../lib/app.js';

	let { data, form } = $props();
</script>

<svelte:head><title>Erase a record · {appName}</title></svelte:head>

<div class="flex max-w-112 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:pr-118">
	<PageHeader class="mb-0" title="Erase a record" back={{ href: '/manage/erase', label: 'Erase a record' }} />
	<p>
		Erase everything <span class="font-mono">{data.who.username}</span> recorded? It cannot be undone. Copies in the
		server’s backups disappear as those backups expire.
	</p>
	<form method="POST" class="flex flex-col gap-3.5" novalidate>
		<Field label="Type the username to confirm" error={form?.error}>
			{#snippet children(control)}
				<Input
					{...control}
					name="username"
					autocomplete="off"
					autocapitalize="none"
					spellcheck={false}
					value={form?.typed ?? ''}
				/>
			{/snippet}
		</Field>
		<Button type="submit" size="lg" variant="destructive">Erase their record</Button>
	</form>
</div>
