<script lang="ts">
	import { Button } from '@hom3lab/tenant-kit-ui';

	type Row = { id: string; deviceLabel: string; lastSeen: string; current: boolean };
	let { data }: { data: { sessions: Row[] } | undefined } = $props();
</script>

<ul class="flex flex-col gap-3">
	{#each data?.sessions ?? [] as s (s.id)}
		<li class="flex flex-col items-start gap-2">
			<span class="min-w-0 [overflow-wrap:anywhere]">
				{s.deviceLabel || 'Unknown device'}{s.current ? ' · This device' : ''}
				<span class="block text-muted-foreground">Last used {s.lastSeen}</span>
			</span>
			{#if !s.current}
				<form method="POST" action="/sessions/revoke">
					<input type="hidden" name="id" value={s.id} />
					<Button type="submit" variant="secondary">
						Sign out
					</Button>
				</form>
			{/if}
		</li>
	{/each}
</ul>
