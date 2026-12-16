<script lang="ts">
	import { onMount } from 'svelte';
	import { cn, RadioGroup } from '@hom3lab/tenant-kit-ui';
	import { NOT_SURE, siteName, type SiteView } from '../dose.js';

	// The front view with the eight sites (design spec 7.2). To choose a site: buttons on the drawing once JavaScript
	// runs, over a radio list that is the whole control without it. To show the sites: the drawing alone, its words
	// being the page's list.
	let {
		sites,
		mode,
		value = $bindable(''),
		error
	}: { sites: SiteView[]; mode: 'select' | 'show'; value?: string; error?: string } = $props();

	let enhanced = $state(false);
	onMount(() => (enhanced = true));
</script>

{#snippet drawing()}
	<svg
		viewBox="0 0 300 400"
		class="absolute inset-0 size-full fill-muted stroke-muted-foreground"
		aria-hidden="true"
		stroke-width="3"
		stroke-linejoin="round"
		stroke-linecap="round"
	>
		<circle cx="150" cy="40" r="26" />
		<path d="M140 66 L140 78 M160 66 L160 78" fill="none" />
		<path
			d="M105 82 Q150 72 195 82 L200 150 Q198 185 192 215 L108 215 Q102 185 100 150 Z"
		/>
		<path d="M105 86 Q86 92 80 130 L68 225 L80 228 L98 140 Z" />
		<path d="M195 86 Q214 92 220 130 L232 225 L220 228 L202 140 Z" />
		<path d="M108 215 L104 385 L132 385 L148 228 Z" />
		<path d="M192 215 L196 385 L168 385 L152 228 Z" />
	</svg>
	<span class="absolute top-0 left-0 text-xs text-muted-foreground" aria-hidden="true">Right</span>
	<span class="absolute top-0 right-0 text-xs text-muted-foreground" aria-hidden="true">Left</span>
{/snippet}

{#snippet marker(s: SiteView, pressed: boolean)}
	{#if pressed && !s.next}
		<svg viewBox="0 0 24 24" class="size-5 fill-none stroke-current" stroke-width="3" aria-hidden="true">
			<path d="M5 12.5 L10 17.5 L19 7" stroke-linecap="round" stroke-linejoin="round" />
		</svg>
	{:else if s.next}
		<span class="text-xs font-semibold">Next</span>
	{/if}
{/snippet}

{#if mode === 'show'}
	<div class="relative aspect-3/4 w-full max-w-75 self-center" role="img" aria-label="Front view of a body with the eight injection sites">
		{@render drawing()}
		{#each sites as s (s.site)}
			<span
				class={cn(
					'absolute grid size-11 -translate-x-1/2 -translate-y-1/2 place-items-center rounded-full border-2 border-primary bg-card text-foreground',
					!s.enabled && 'border-dashed border-muted-foreground'
				)}
				data-site={s.site}
				aria-hidden="true"
			>
				{@render marker(s, false)}
			</span>
		{/each}
	</div>
{:else}
	<RadioGroup.Root name="site" legend="Site" bind:value aria-invalid={error ? 'true' : undefined}>
		{#if enhanced}
			<div class="relative mb-2 aspect-3/4 w-full max-w-75 self-center">
				{@render drawing()}
				{#each sites.filter((s) => s.enabled || s.site === value) as s (s.site)}
					<button
						type="button"
						class={cn(
							'absolute grid size-11 -translate-x-1/2 -translate-y-1/2 place-items-center rounded-full border-2 border-primary bg-card text-foreground',
							value === s.site && 'bg-primary text-primary-foreground'
						)}
						data-site={s.site}
						aria-pressed={value === s.site}
						aria-label={siteName(s)}
						title={siteName(s)}
						onclick={() => (value = s.site)}
					>
						{@render marker(s, value === s.site)}
					</button>
				{/each}
			</div>
			<button
				type="button"
				class={cn(
					'min-h-11 self-center rounded-full border-2 border-primary bg-card px-4 text-sm font-semibold text-foreground',
					value === NOT_SURE && 'bg-primary text-primary-foreground'
				)}
				aria-pressed={value === NOT_SURE}
				onclick={() => (value = NOT_SURE)}
			>
				Not sure
			</button>
		{/if}
		{#each sites.filter((s) => s.enabled || s.site === value) as s (s.site)}
			<RadioGroup.Item value={s.site}>{siteName(s)}</RadioGroup.Item>
		{/each}
		<RadioGroup.Item value={NOT_SURE}>Not sure</RadioGroup.Item>
		{#if error}
			<p class="text-(length:--font-size-secondary-sm) font-semibold text-destructive">{error}</p>
		{/if}
	</RadioGroup.Root>
{/if}

<style>
	/* Marker centres on the 300 × 400 drawing; the person's left is on the viewer's right. */
	[data-site='abdomen_upper_right'] { left: 40.67%; top: 33.75%; }
	[data-site='abdomen_upper_left'] { left: 59.33%; top: 33.75%; }
	[data-site='abdomen_lower_right'] { left: 40.67%; top: 47.5%; }
	[data-site='abdomen_lower_left'] { left: 59.33%; top: 47.5%; }
	[data-site='thigh_right'] { left: 41.67%; top: 67.5%; }
	[data-site='thigh_left'] { left: 58.33%; top: 67.5%; }
	[data-site='arm_right_back'] { left: 29.33%; top: 31.25%; }
	[data-site='arm_left_back'] { left: 70.67%; top: 31.25%; }
</style>
