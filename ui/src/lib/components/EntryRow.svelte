<script lang="ts">
	import { inSheet } from '../sheet.js';

	// One entry in an EntryList: when it was and what it says; with a href the row opens its edit form.
	let { time, text, href = '', title = '' }: { time: string; text: string; href?: string; title?: string } = $props();
	const row = '-mx-3.5 col-span-full grid min-h-14 grid-cols-subgrid items-center px-3.5 py-2';
</script>

{#snippet cells()}
	<span class="whitespace-nowrap tabular-nums text-muted-foreground">{time}</span>
	<span class="wrap-anywhere @max-[15rem]:col-start-1">{text}</span>
{/snippet}

{#if href}
	<a {href} data-drawer={title} onclick={inSheet} class="{row} hover:bg-accent">
		{@render cells()}<svg
			viewBox="0 0 24 24"
			fill="none"
			stroke="currentColor"
			stroke-width="2"
			stroke-linecap="round"
			stroke-linejoin="round"
			class="size-4 text-muted-foreground @max-[15rem]:col-start-2 @max-[15rem]:row-span-2 @max-[15rem]:row-start-1"
			aria-hidden="true"
		>
			<path d="m9 18 6-6-6-6" />
		</svg>
	</a>
{:else}
	<p class={row}>{@render cells()}</p>
{/if}
