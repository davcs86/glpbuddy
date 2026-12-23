<script lang="ts">
	import { ticksFor } from '../chart.js';
	import { formatLevel } from '../level.js';

	// The estimated level chart (design spec 8.3; COMPONENTS §12): one line per curve, the part after now dashed and
	// labelled "Planned", a tick per dose on the time axis. With two or more curves each is drawn against its own peak,
	// because the units are not comparable. The numbers are also in the page's text and table.
	export type ChartCurve = {
		key: string;
		name: string;
		unit: string;
		slot: number;
		points: { at: number; value: number; planned: boolean }[];
		doses: number[];
		markers: { at: number; value: number }[];
		highest: number;
	};
	let {
		zone,
		from,
		to,
		now,
		curves,
		percent,
		label,
		describedby,
		compact = false
	}: {
		/** The person's time zone: the dates of the axis are days there. */
		zone: string;
		from: number;
		to: number;
		now: number;
		curves: ChartCurve[];
		/** Draw each curve as a percentage of its own peak in the range (two or more medications). */
		percent: boolean;
		label: string;
		describedby: string;
		compact?: boolean;
	} = $props();

	const W = 320;
	const H = $derived(compact ? 130 : 200);
	const L = 50;
	const R = 6;
	const T = 18;
	const B = 20;
	const span = $derived(Math.max(1, to - from));
	const x = (at: number) => L + ((at - from) / span) * (W - L - R);
	/** A curve's value as it is plotted: its own percentage of its peak, or the amount in its unit. */
	const plotted = (c: ChartCurve, value: number) =>
		percent ? (c.highest > 0 ? (value / c.highest) * 100 : 0) : value / minor(c.unit);
	const minor = (unit: string) => (unit === 'mcg' ? 1 : 1000);

	// The axis starts at zero: an estimate is never negative, so a tick below it would be a number nobody can read.
	const scale = $derived.by(() => {
		const values = curves.flatMap((c) => c.points.map((p) => plotted(c, p.value)));
		const { high, ticks } = ticksFor(0, Math.max(percent ? 100 : 0, ...values, 0));
		const above = ticks.filter((v) => v >= 0);
		return { low: 0, high, ticks: above.length > 0 ? above : [0, high] };
	});
	const y = (v: number) => T + ((scale.high - v) / (scale.high - scale.low || 1)) * (H - T - B);

	/** A curve's colour: a mix of the palette's two text colours by its slot; never a colour that grades. */
	const colour = (slot: number) =>
		`color-mix(in oklch, var(--foreground) ${Math.round(100 - (Math.min(slot, 7) * 55) / 7)}%, var(--muted-foreground))`;

	/** The points of a part of a curve, as an SVG polyline; the planned part starts at the last recorded point. */
	function line(c: ChartCurve, planned: boolean) {
		const points = c.points.filter((p) => p.planned === planned);
		if (planned) {
			const last = c.points.filter((p) => !p.planned).at(-1);
			if (last) points.unshift(last);
		}
		return points.map((p) => `${x(p.at).toFixed(1)},${y(plotted(c, p.value)).toFixed(1)}`).join(' ');
	}

	const tick = (v: number) => (percent ? `${Math.round(v)} %` : formatLevel(v * minor(curves[0]?.unit ?? 'mg'), curves[0]?.unit ?? 'mg'));
	const fmtDate = (ms: number) =>
		new Intl.DateTimeFormat('en-GB', { timeZone: zone, day: 'numeric', month: 'short' }).format(ms);
	/** "Planned" starts at now, and ends at the edge when the planned part is narrower than the word. */
	const PLANNED_WIDTH = 50;
	const plannedFits = $derived(x(now) + 3 + PLANNED_WIDTH <= W);
	const anyPlanned = $derived(curves.some((c) => c.points.some((p) => p.planned)));
	const anyMarker = $derived(curves.some((c) => c.markers.length > 0));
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
			>{tick(t)}</text
		>
	{/each}
	<text x={L} y={H - 6} font-size="11" class="fill-muted-foreground" data-tick>{fmtDate(from)}</text>
	<text x={W - R} y={H - 6} text-anchor="end" font-size="11" class="fill-muted-foreground" data-tick>{fmtDate(to)}</text
	>
	{#each curves as c (c.key)}
		{#each c.doses as d, i (`${c.key}:${i}`)}
			<line x1={x(d)} x2={x(d)} y1={H - B} y2={H - B - 6} style="stroke: {colour(c.slot)}" stroke-width="1.5" />
		{/each}
		<polyline points={line(c, false)} fill="none" style="stroke: {colour(c.slot)}" stroke-width="1.5" />
		{#if c.points.some((p) => p.planned)}
			<polyline
				points={line(c, true)}
				fill="none"
				style="stroke: {colour(c.slot)}"
				stroke-width="1.5"
				stroke-dasharray="5 4"
			/>
		{/if}
		{#each c.markers as m, i (`${c.key}:m${i}`)}
			<circle
				cx={x(m.at)}
				cy={y(plotted(c, m.value))}
				r="4"
				class="fill-card stroke-foreground"
				stroke-width="1.5"
				data-marker
			/>
		{/each}
	{/each}
	{#if anyPlanned}
		<line x1={x(now)} x2={x(now)} y1={T} y2={H - B} class="stroke-muted-foreground" stroke-width="1" />
		<text
			x={plannedFits ? x(now) + 3 : W - R}
			y={T - 5}
			text-anchor={plannedFits ? 'start' : 'end'}
			font-size="12"
			class="fill-foreground">Planned</text
		>
	{/if}
</svg>
{#if percent}
	<p class="text-(length:--font-size-secondary-sm) text-muted-foreground">
		% of each medication's peak in this range
	</p>
{/if}
<ul aria-label="Legend" class="flex flex-wrap gap-x-4 gap-y-1 text-(length:--font-size-secondary-sm)">
	{#each curves as c (c.key)}
		<li class="flex items-center gap-1.5">
			<span class="inline-block size-3 rounded-full" style="background: {colour(c.slot)}"></span>{c.name}
		</li>
	{/each}
	{#if anyMarker}
		<li class="flex items-center gap-1.5">
			<svg viewBox="0 0 12 12" class="size-3" aria-hidden="true">
				<circle cx="6" cy="6" r="4" class="fill-card stroke-foreground" stroke-width="1.5" />
			</svg>Side effect
		</li>
	{/if}
	{#if anyPlanned}
		<li class="flex items-center gap-1.5">
			<svg viewBox="0 0 20 6" class="h-1.5 w-5" aria-hidden="true">
				<line x1="0" x2="20" y1="3" y2="3" class="stroke-foreground" stroke-width="1.5" stroke-dasharray="5 4" />
			</svg>Planned
		</li>
	{/if}
</ul>
