<script lang="ts">
	import { ticksFor } from '../chart.js';
	import { formatTick, type WeightUnitName } from '../weight.js';

	// The weight chart (design spec 9.1, 9.2; COMPONENTS §12): daily values joined in segments coloured by the dose in
	// effect, the 7-day trend, dose-change markers and the goal or the maintenance band. The numbers are also in the page's text and table.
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
		band,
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
		/** The maintenance band's edges as plotted; with one there is no goal line. */
		band: { low: number; high: number; label: string } | null;
		label: string;
		describedby: string;
	} = $props();

	const W = 320;
	const H = 200;
	const L = 50;
	const R = 6;
	const B = 20;
	/** About the width of a label of 12 px type; never less than it takes. */
	const widthOf = (text: string) => text.length * 7;
	const dayOf = (date: string) => Date.parse(`${date}T00:00:00Z`) / 86_400_000;
	const span = $derived(Math.max(1, dayOf(to) - dayOf(from)));
	const x = (date: string) => L + ((dayOf(date) - dayOf(from)) / span) * (W - L - R);

	// A dose label starts at its line and runs right. One that would touch the label before it goes on a second line; with
	// no room there or at the edge it is left out, and the legend carries it.
	const marks = $derived.by(() => {
		const end = [0, 0];
		return changes.map((c) => {
			const at = x(c.date);
			const stop = at + 3 + widthOf(c.label);
			// A line that rises to the first row crosses the second, so both must be free there.
			const row = stop > W ? -1 : at >= Math.max(end[0], end[1]) ? 0 : at >= end[1] ? 1 : -1;
			if (row >= 0) end[row] = stop + 3;
			return { ...c, at, row };
		});
	});
	const T = $derived(marks.some((m) => m.row === 1) ? 32 : 18);

	const scale = $derived.by(() => {
		const all = [...days.flatMap((d) => [d.value, d.trend]), ...(goal ? [goal.value] : []), ...(band ? [band.low, band.high] : [])];
		return ticksFor(Math.min(...all), Math.max(...all));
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
	/** Where the goal's label hides nothing of the weights: over or under its line, at the right end or the left. */
	const goalLabel = $derived.by(() => {
		if (!goal) return null;
		const width = widthOf(goal.label);
		const at = y(goal.value);
		const lines = [days.map((d) => ({ x: x(d.date), y: y(d.value) })), days.map((d) => ({ x: x(d.date), y: y(d.trend) }))];
		const free = (left: number, top: number) =>
			top >= T &&
			top + 16 <= H - B &&
			!lines.some((points) =>
				points.some((p, i) => {
					const q = points[i + 1] ?? p;
					if (q.x < left - 3 || p.x > left + width + 3) return false;
					return Math.max(p.y, q.y) > top - 3 && Math.min(p.y, q.y) < top + 19;
				})
			);
		const places = [W - R - width, L].flatMap((left) => [at - 18, at + 2].map((top) => ({ left, top, width })));
		return places.find((p) => free(p.left, p.top)) ?? places[0];
	});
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
	{#if band}
		<rect x={L} y={y(band.high)} width={W - L - R} height={y(band.low) - y(band.high)} class="fill-muted" />
		{#each [band.high, band.low] as edge (edge)}
			<line
				x1={L}
				x2={W - R}
				y1={y(edge)}
				y2={y(edge)}
				class="stroke-muted-foreground"
				stroke-width="1"
				stroke-dasharray="4 3"
			/>
		{/each}
	{/if}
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
	{/if}
	{#each marks as m (m.date)}
		<line
			x1={m.at}
			x2={m.at}
			y1={m.row === 0 ? 2 : m.row === 1 ? 18 : T}
			y2={H - B}
			class="stroke-muted-foreground"
			stroke-width="1"
			stroke-dasharray="4 3"
		/>
		{#if m.row >= 0}
			<text x={m.at + 3} y={m.row === 0 ? 12 : 28} font-size="12" class="fill-foreground" data-dose>{m.label}</text>
		{/if}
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
	{#if goal && goalLabel}
		<rect x={goalLabel.left} y={goalLabel.top} width={goalLabel.width} height="16" class="fill-card" />
		<text
			x={goalLabel.left + goalLabel.width / 2}
			y={goalLabel.top + 12}
			text-anchor="middle"
			font-size="12"
			class="fill-foreground"
			data-goal>{goal.label}</text
		>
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
	{#if band}
		<li class="flex items-center gap-1.5">
			<svg viewBox="0 0 20 10" class="h-2.5 w-5" aria-hidden="true">
				<rect x="0" y="0" width="20" height="10" class="fill-muted" />
				<line x1="0" x2="20" y1="0.5" y2="0.5" class="stroke-muted-foreground" stroke-width="1" stroke-dasharray="4 3" />
				<line x1="0" x2="20" y1="9.5" y2="9.5" class="stroke-muted-foreground" stroke-width="1" stroke-dasharray="4 3" />
			</svg>{band.label}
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
