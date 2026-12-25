<script lang="ts">
	import { Button, Card } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../lib/app.js';

	let { data } = $props();
</script>

<svelte:head><title>Everything was erased · {appName}</title></svelte:head>

<!-- After erasing (the erase page spec). Anyone can open it, so it names nobody. -->
<main class="flex min-h-dvh items-center justify-center bg-background px-5 py-6 text-foreground">
	<Card.Root class="w-full max-w-100">
		<Card.Header>
			<Card.Title level={1}>{appName}</Card.Title>
			<Card.Description>
				Everything you recorded was erased. Your account is still there; signing in again starts an empty record.
			</Card.Description>
		</Card.Header>
		<Card.Content class="flex flex-col gap-3.5">
			{#if data.devices}
				<p>Your other devices may still be signed in.</p>
			{/if}
			<Button href="/login" size="xl" class="w-full">Sign in</Button>
		</Card.Content>
	</Card.Root>
</main>
