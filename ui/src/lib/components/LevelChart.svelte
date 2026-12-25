<script lang="ts">
	import { DRAWING, ticksFor } from '../chart.js';
	import { dayLabel } from '@hom3lab/tenant-kit-ui';
	import { formatLevel } from '../level.js';

	// The estimated level chart (design spec 8.3; COMPONENTS §12): one line per curve, the part after now dashed and
	// labelled "Planned", a tick per dose on the time axis and the curve's own shape on it. With two or more curves each
	// is drawn against its own peak, because the units are not comparable, and has a number at its end. The amounts are
	// also in the page's text and table.
	export type ChartCurve = {
		key: string;
		name: string;
		unit: string;
		number: number;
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
	const L = 50;
	const T = 18;
	const B = 20;
	const several = $derived(curves.length > 1);
	/** Several curves have their numbers right of the plot. */
	const R = $derived(several ? 24 : 6);
	const NUMBER_HEIGHT = 12;
	/** The height grows by a number's while the numbers of all curves do not fit above each other. */
	const H = $derived.by(() => {
		const height = compact ? 130 : 200;
		const missing = curves.length * NUMBER_HEIGHT - (height - T - B);
		return height + Math.max(0, Math.ceil(missing / NUMBER_HEIGHT)) * NUMBER_HEIGHT;
	});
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

	/** A curve's tone, between the palette's two text colours, spread over the curves drawn; never a colour that grades. */
	const tone = (i: number) =>
		`color-mix(in oklch, var(--foreground) ${several ? Math.round(100 - (i * 100) / (curves.length - 1)) : 100}%, var(--muted-foreground))`;

	/** The filled shapes that tell the curves apart, around 0,0: a circle, a square, a triangle, a diamond and so on. */
	const SHAPES = [
		'M-3.6 0a3.6 3.6 0 1 0 7.2 0a3.6 3.6 0 1 0 -7.2 0Z',
		'M-3.3 -3.3H3.3V3.3H-3.3Z',
		'M0 -4.4L4.2 3.2H-4.2Z',
		'M0 -4.8L4.8 0L0 4.8L-4.8 0Z',
		'M0 4.4L4.2 -3.2H-4.2Z',
		'M-1.4 -4.4H1.4V-1.4H4.4V1.4H1.4V4.4H-1.4V1.4H-4.4V-1.4H-1.4Z',
		'M-4 -4H4L-4 4H4Z',
		'M0 -5L1.4 -1.4L5 0L1.4 1.4L0 5L-1.4 1.4L-5 0L-1.4 -1.4Z'
	];
	const shape = (i: number) => SHAPES[i % SHAPES.length];

	/** The height of a curve at an instant, between the two points around it. */
	function heightAt(c: ChartCurve, at: number): number | undefined {
		const i = c.points.findIndex((p) => p.at >= at);
		const after = c.points[i];
		if (after?.at === at) return y(plotted(c, after.value));
		if (i < 1) return undefined;
		const before = c.points[i - 1];
		const share = (at - before.at) / (after.at - before.at);
		return y(plotted(c, before.value + share * (after.value - before.value)));
	}

	/** Where a curve's shape stands: at its logged doses, at most one per 40 units of width. */
	function shapesOf(c: ChartCurve) {
		const places: { x: number; y: number }[] = [];
		for (const at of c.doses) {
			const height = heightAt(c, at);
			if (height !== undefined && x(at) - (places.at(-1)?.x ?? -Infinity) >= 40) places.push({ x: x(at), y: height });
		}
		return places;
	}

	/** The numbers: right of each curve's end, pushed apart in the order of the ends where they are closer than one is high. */
	const numbers = $derived.by(() => {
		if (!several) return [];
		const edge = W - R;
		const all = curves.flatMap((c) => {
			const end = c.points.at(-1);
			if (!end) return [];
			const width = 7 * String(c.number).length;
			// One that would touch the numbers at the edge joins them.
			const left = x(end.at) + 4 + width > edge ? edge + 4 : x(end.at) + 4;
			const at = y(plotted(c, end.value));
			return [{ key: c.key, number: c.number, width, endX: x(end.at), endY: at, left, at }];
		});
		const [top, bottom] = [T + 2, H - B - 4];
		for (const left of new Set(all.map((n) => n.left))) {
			const column = all.filter((n) => n.left === left).sort((p, q) => p.endY - q.endY || p.number - q.number);
			column.forEach((n, i) => (n.at = Math.max(n.at, i === 0 ? top : column[i - 1].at + NUMBER_HEIGHT)));
			for (let i = column.length - 1; i >= 0; i--)
				column[i].at = Math.min(column[i].at, i === column.length - 1 ? bottom : column[i + 1].at - NUMBER_HEIGHT);
		}
		return all;
	});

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
	const fmtDate = (ms: number) => dayLabel(ms, now, zone);
	/** "Planned" starts at now, and ends at the edge when the planned part is narrower than the word. */
	const PLANNED_WIDTH = 50;
	const plannedFits = $derived(x(now) + 3 + PLANNED_WIDTH <= W);
	const anyPlanned = $derived(curves.some((c) => c.points.some((p) => p.planned)));
	const anyMarker = $derived(curves.some((c) => c.markers.length > 0));
</script>

<svg
	viewBox="0 0 {W} {H}"
	class={DRAWING}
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
	{#each curves as c, i (c.key)}
		{#each c.doses as d, di (`${c.key}:${di}`)}
			<line x1={x(d)} x2={x(d)} y1={H - B} y2={H - B - 6} style="stroke: {tone(i)}" stroke-width="1.5" />
		{/each}
		<polyline points={line(c, false)} fill="none" style="stroke: {tone(i)}" stroke-width="1.5" />
		{#if c.points.some((p) => p.planned)}
			<polyline
				points={line(c, true)}
				fill="none"
				style="stroke: {tone(i)}"
				stroke-width="1.5"
				stroke-dasharray="5 4"
			/>
		{/if}
		{#each shapesOf(c) as at (at.x)}
			<path d={shape(i)} transform="translate({at.x.toFixed(1)} {at.y.toFixed(1)})" style="fill: {tone(i)}" data-shape />
		{/each}
		{#each c.markers as m, mi (`${c.key}:m${mi}`)}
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
	{#each numbers as n (n.key)}
		{#if n.left < W - R}
			<rect x={n.left - 1.5} y={n.at - 6} width={n.width + 3} height={NUMBER_HEIGHT} class="fill-card" />
		{/if}
		{#if Math.abs(n.at - n.endY) > 1}
			<line x1={n.endX} y1={n.endY} x2={n.left - 0.5} y2={n.at} class="stroke-muted-foreground" stroke-width="0.75" />
		{/if}
		<text x={n.left} y={n.at + 4} font-size="12" font-weight="600" class="fill-foreground" data-number>{n.number}</text>
	{/each}
</svg>
{#if percent}
	<p class="text-(length:--font-size-secondary-sm) text-muted-foreground">
		% of each medication’s peak in this range
	</p>
{/if}
<ul aria-label="Legend" class="flex flex-wrap gap-x-4 gap-y-1 text-(length:--font-size-secondary-sm)">
	{#each curves as c, i (c.key)}
		<li class="flex items-center gap-1.5">
			<svg viewBox="0 0 20 12" class="h-3 w-5 shrink-0" aria-hidden="true">
				<line x1="0" x2="20" y1="6" y2="6" style="stroke: {tone(i)}" stroke-width="1.5" />
				<path d={shape(i)} transform="translate(10 6)" style="fill: {tone(i)}" data-shape />
			</svg>
			{#if c.number}<span class="font-semibold" data-number>{c.number}</span>{/if}
			<span class="wrap-anywhere">{c.name}</span>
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
