<script lang="ts">
	import { formatTick, type WeightUnitName } from '../weight.js';

	// The weight chart (design spec 9.1, 9.2; COMPONENTS §12): daily values joined in segments coloured by the dose in
	// effect, the 7-day trend, dose-change markers and the goal. The numbers are also in the page's text and table.
	export type ChartDay = { date: string; value: number; trend: number; rank: number };
	let {
		from,
		to,
		unit,
		days,
		amounts,
		coloured,
		changes,
		goal,
		label,
		describedby
	}: {
		from: string;
		to: string;
		unit: WeightUnitName;
		days: ChartDay[];
		/** The dose amounts in effect in the range, ascending; a day's rank indexes them, −1 before the first dose. */
		amounts: string[];
		coloured: boolean;
		changes: { date: string; label: string }[];
		goal: { value: number; label: string } | null;
		label: string;
		describedby: string;
	} = $props();

	const W = 320;
	const H = 200;
	const L = 50;
	const R = 6;
	const T = 18;
	const B = 20;
	const dayOf = (date: string) => Date.parse(`${date}T00:00:00Z`) / 86_400_000;
	const span = $derived(Math.max(1, dayOf(to) - dayOf(from)));
	const x = (date: string) => L + ((dayOf(date) - dayOf(from)) / span) * (W - L - R);

	const scale = $derived.by(() => {
		const all = [...days.flatMap((d) => [d.value, d.trend]), ...(goal ? [goal.value] : [])];
		let lo = Math.min(...all);
		let hi = Math.max(...all);
		if (hi - lo < 1) [lo, hi] = [lo - 0.5, hi + 0.5];
		const raw = (hi - lo) / 3;
		const step = [0.2, 0.5, 1, 2, 5, 10, 20, 50, 100].find((s) => s >= raw) ?? 200;
		const low = Math.floor(lo / step) * step;
		const high = Math.ceil(hi / step) * step;
		const ticks: number[] = [];
		for (let v = low; v <= high + step / 2; v += step) ticks.push(Math.round(v * 10) / 10);
		return { low, high, ticks };
	});
	const y = (v: number) => T + ((scale.high - v) / (scale.high - scale.low)) * (H - T - B);

	/** A dose step's colour: a mix of the palette's two text colours by the amount's rank; none is the quieter one. */
	function colour(rank: number) {
		if (!coloured) return 'var(--foreground)';
		if (rank < 0) return 'var(--muted-foreground)';
		const pct = amounts.length === 1 ? 100 : Math.round(35 + (65 * rank) / (amounts.length - 1));
		return `color-mix(in oklch, var(--foreground) ${pct}%, var(--muted-foreground))`;
	}
	const trend = $derived(days.map((d) => `${x(d.date).toFixed(1)},${y(d.trend).toFixed(1)}`).join(' '));
	const fmtDate = (date: string) =>
		new Intl.DateTimeFormat('en-GB', { timeZone: 'UTC', day: 'numeric', month: 'short' }).format(Date.parse(date));
	const before = $derived(coloured && days.some((d) => d.rank < 0));
</script>

<svg
	viewBox="0 0 {W} {H}"
	class="h-auto w-full max-w-100"
	role="img"
	aria-label={label}
	aria-describedby={describedby}
>
	{#each scale.ticks as t (t)}
		<line x1={L} x2={W - R} y1={y(t)} y2={y(t)} class="stroke-border" stroke-width="1" />
		<text x={L - 4} y={y(t) + 4} text-anchor="end" font-size="11" class="fill-muted-foreground" data-tick
			>{formatTick(t, unit)}</text
		>
	{/each}
	<text x={L} y={H - 6} font-size="11" class="fill-muted-foreground" data-tick>{fmtDate(from)}</text>
	<text x={W - R} y={H - 6} text-anchor="end" font-size="11" class="fill-muted-foreground" data-tick
		>{fmtDate(to)}</text
	>
	{#if goal}
		<line
			x1={L}
			x2={W - R}
			y1={y(goal.value)}
			y2={y(goal.value)}
			class="stroke-muted-foreground"
			stroke-width="1.5"
			stroke-dasharray="2 3"
		/>
		<text x={W - R} y={y(goal.value) - 4} text-anchor="end" font-size="12" class="fill-foreground">{goal.label}</text>
	{/if}
	{#each changes as c (c.date)}
		<line
			x1={x(c.date)}
			x2={x(c.date)}
			y1={T}
			y2={H - B}
			class="stroke-muted-foreground"
			stroke-width="1"
			stroke-dasharray="4 3"
		/>
		<text
			x={x(c.date) + (x(c.date) > W / 2 ? -3 : 3)}
			y={T - 5}
			text-anchor={x(c.date) > W / 2 ? 'end' : 'start'}
			font-size="12"
			class="fill-foreground">{c.label}</text
		>
	{/each}
	{#each days as d, i (d.date)}
		{#if i > 0}
			<line
				x1={x(days[i - 1].date)}
				y1={y(days[i - 1].value)}
				x2={x(d.date)}
				y2={y(d.value)}
				style="stroke: {colour(d.rank)}"
				stroke-width="1.5"
			/>
		{/if}
		<circle cx={x(d.date)} cy={y(d.value)} r="2.5" style="fill: {colour(d.rank)}" />
	{/each}
	{#if days.length > 1}
		<polyline points={trend} fill="none" class="stroke-primary" stroke-width="2.5" stroke-dasharray="6 4" />
	{/if}
</svg>
<ul aria-label="Legend" class="flex flex-wrap gap-x-4 gap-y-1 text-(length:--font-size-secondary-sm)">
	{#if before}
		<li class="flex items-center gap-1.5">
			<span class="inline-block size-3 rounded-full" style="background: {colour(-1)}"></span>Before the first dose
		</li>
	{/if}
	{#if coloured}
		{#each amounts as a, i (a)}
			<li class="flex items-center gap-1.5">
				<span class="inline-block size-3 rounded-full" style="background: {colour(i)}"></span>{a}
			</li>
		{/each}
	{/if}
	{#if days.length > 1}
		<li class="flex items-center gap-1.5">
			<svg viewBox="0 0 20 6" class="h-1.5 w-5" aria-hidden="true">
				<line x1="0" x2="20" y1="3" y2="3" class="stroke-primary" stroke-width="2.5" stroke-dasharray="6 4" />
			</svg>7-day trend
		</li>
	{/if}
	{#if goal}
		<li class="flex items-center gap-1.5">
			<svg viewBox="0 0 20 6" class="h-1.5 w-5" aria-hidden="true">
				<line x1="0" x2="20" y1="3" y2="3" class="stroke-muted-foreground" stroke-width="1.5" stroke-dasharray="2 3" />
			</svg>Goal
		</li>
	{/if}
</ul>
