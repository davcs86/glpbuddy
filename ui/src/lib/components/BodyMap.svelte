<script lang="ts">
	import { onMount } from 'svelte';
	import { cn, Collapsible, RadioGroup } from '@hom3lab/tenant-kit-ui';
	import { NOT_SURE, siteLine, siteName, type SiteView } from '../dose.js';

	// The front view with the eight sites (design spec 7.2). `select` works without JavaScript through the open radio
	// list, which folds once the buttons on the drawing do; `show` is the drawing alone, its words being the page's list.
	let {
		sites,
		mode,
		value = $bindable(''),
		error
	}: { sites: SiteView[]; mode: 'select' | 'show'; value?: string; error?: string } = $props();

	let enhanced = $state(false);
	onMount(() => (enhanced = true));
	// The buttons choose through the list's radios, so that the form hears of it as of any other field.
	let group = $state<HTMLFieldSetElement | null>(null);
	const choose = (site: string) => group?.querySelector<HTMLInputElement>(`input[value="${site}"]`)?.click();
	const offered = $derived(sites.filter((s) => s.enabled || s.site === value));
	const chosen = $derived(sites.find((s) => s.site === value));
	const choice = $derived(chosen ? siteLine(chosen) : value === NOT_SURE ? 'Not sure' : '');
	const circle =
		'absolute grid -translate-x-1/2 -translate-y-1/2 place-items-center rounded-full border-2 border-primary bg-card text-foreground';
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
		<path d="M107 84 Q86 88 74 104 L40 150 L22 224 L37 229 L61 164 L101 124 Z" />
		<path d="M193 84 Q214 88 226 104 L260 150 L278 224 L263 229 L239 164 L199 124 Z" />
		<path d="M108 215 L104 385 L132 385 L148 228 Z" />
		<path d="M192 215 L196 385 L168 385 L152 228 Z" />
	</svg>
	<span class="absolute top-0 left-0 text-xs text-muted-foreground" aria-hidden="true">Right</span>
	<span class="absolute top-0 right-0 text-xs text-muted-foreground" aria-hidden="true">Left</span>
{/snippet}

{#snippet marker(s: SiteView, pressed: boolean)}
	{#if pressed}
		<svg viewBox="0 0 24 24" width="20" height="20" class="fill-none stroke-current" stroke-width="3" aria-hidden="true">
			<path d="M5 12.5 L10 17.5 L19 7" stroke-linecap="round" stroke-linejoin="round" />
		</svg>
	{/if}
	{#if s.next}
		<span
			class={cn(
				'absolute rounded-sm bg-card px-1 text-xs font-semibold text-foreground',
				!/^(abdomen_lower|thigh)/.test(s.site) ? 'bottom-full mb-3' : s.site.endsWith('left') ? 'left-full ml-3' : 'right-full mr-3'
			)}>Next</span
		>
	{/if}
{/snippet}

{#snippet list()}
	{#each offered as s (s.site)}
		<RadioGroup.Item value={s.site}>{siteName(s)}</RadioGroup.Item>
	{/each}
	<RadioGroup.Item value={NOT_SURE}>Not sure</RadioGroup.Item>
{/snippet}

{#if mode === 'show'}
	<div class="relative aspect-3/4 w-full max-w-75 self-center" role="img" aria-label="Front view of a body with the eight injection sites">
		{@render drawing()}
		{#each sites as s (s.site)}
			<span
				class={cn(circle, s.next && 'border-8', !s.enabled && 'border-dashed border-muted-foreground')}
				data-site={s.site}
				aria-hidden="true"
			>
				{@render marker(s, false)}
			</span>
		{/each}
	</div>
{:else}
	<RadioGroup.Root name="site" legend="Site" bind:ref={group} bind:value aria-invalid={error ? 'true' : undefined}>
		{#if enhanced}
			<div class="relative aspect-3/4 w-full max-w-75 justify-self-center">
				{@render drawing()}
				{#each offered as s (s.site)}
					<button
						type="button"
						class={cn(circle, s.next && 'border-8', value === s.site && 'bg-primary text-primary-foreground')}
						data-site={s.site}
						aria-pressed={value === s.site}
						aria-label={siteName(s)}
						title={siteName(s)}
						onclick={() => choose(s.site)}
					>
						{@render marker(s, value === s.site)}
					</button>
				{/each}
			</div>
			{#if choice}
				<p class="text-center text-(length:--font-size-secondary-sm)" data-choice>{choice}</p>
			{/if}
			<button
				type="button"
				class={cn(
					'min-h-11 justify-self-center rounded-full border-2 border-primary bg-card px-4 text-sm font-semibold text-foreground',
					value === NOT_SURE && 'bg-primary text-primary-foreground'
				)}
				aria-pressed={value === NOT_SURE}
				onclick={() => choose(NOT_SURE)}
			>
				Not sure
			</button>
			<Collapsible.Root>
				<Collapsible.Trigger>All sites as a list</Collapsible.Trigger>
				<Collapsible.Content class="grid gap-2">{@render list()}</Collapsible.Content>
			</Collapsible.Root>
		{:else}
			{@render list()}
		{/if}
		{#if error}
			<p class="text-(length:--font-size-secondary-sm) font-semibold text-destructive">{error}</p>
		{/if}
	</RadioGroup.Root>
{/if}

<style>
	/* Not in rem: larger text moves the centres no further apart. */
	[data-site] { width: 44px; height: 44px; }
	/* Marker centres on the 300 × 400 drawing, at least 52 apart; the person's left is on the viewer's right. */
	[data-site='abdomen_upper_right'] { left: 41.33%; top: 33.75%; }
	[data-site='abdomen_upper_left'] { left: 58.67%; top: 33.75%; }
	[data-site='abdomen_lower_right'] { left: 41.33%; top: 47.5%; }
	[data-site='abdomen_lower_left'] { left: 58.67%; top: 47.5%; }
	[data-site='thigh_right'] { left: 41.33%; top: 67.5%; }
	[data-site='thigh_left'] { left: 58.67%; top: 67.5%; }
	[data-site='arm_right_back'] { left: 22%; top: 33%; }
	[data-site='arm_left_back'] { left: 78%; top: 33%; }
</style>
