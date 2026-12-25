import type { LevelCurve, LevelSeries, LevelSideEffects } from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import { dayLabel } from '@hom3lab/tenant-kit-ui';
import { formatLevel } from '../level.js';
import { effectLabel } from '../sideEffects.js';
import { msOf } from './records.js';
import { sideEffectView } from './sideEffects.js';

/** A highest or lowest estimate: the amount in the medication's unit and the day it falls on. */
export type ExtremeView = { amount: string; on: string };

/** One curve as the level page and Home's card show it: its numbers as text, and the points the SVG draws. */
export type CurveView = {
	key: string;
	name: string;
	unit: string;
	/** Its number among several curves, on the chart and before its name; 0 for the only one. */
	number: number;
	custom: boolean;
	/** "Ozempic: about 1.42 mg" (the level page spec's Now row). */
	now: string;
	nowAmount: string;
	peak: ExtremeView | null;
	trough: ExtremeView | null;
	/** The fixed "How this is worked out" block of the level page spec. */
	worked: string;
	source: string;
	points: { at: number; value: number; planned: boolean }[];
	doses: number[];
	/** Side effects on this curve, in minor units like the points; empty unless the overlay is on. */
	markers: { at: number; value: number }[];
	planned: { at: number; text: string }[];
	highest: number;
};

/** The level series as a page shows it, with the fixed sentences of design spec 8.4. */
export type LevelView = {
	/** The person's time zone, for the dates under the chart. */
	zone: string;
	from: number;
	to: number;
	now: number;
	curves: CurveView[];
	disclaimer: string;
	customDisclaimer: string;
	withoutValues: string[];
	/** True while two or more curves are drawn: then each is drawn against its own peak (design spec 8.3). */
	percent: boolean;
};

function curveView(c: LevelCurve, zone: string, version: number, number: number): CurveView {
	const points = c.samples.map((s) => ({ at: msOf(s.at) ?? 0, value: s.amountMinor, planned: s.planned }));
	const highest = points.reduce((hi, p) => Math.max(hi, p.value), 0);
	const amount = (minor: number) => formatLevel(minor, c.unit);
	const day = (ms: number) => dayLabel(ms, Date.now(), zone);
	const extreme = (at: number | undefined, value: number | undefined): ExtremeView | null =>
		at === undefined || value === undefined ? null : { amount: amount(value), on: day(at) };
	const source = c.custom
		? 'Your own values.'
		: `Source: ${c.halfLifeCitation?.document ?? ''}, ${c.halfLifeCitation?.section ?? ''}, revised ${
				c.halfLifeCitation?.revised ?? ''
			}. Catalogue version ${version}.`;
	return {
		key: c.key,
		name: c.name,
		unit: c.unit,
		number,
		custom: c.custom,
		now: `${c.name}: about ${amount(c.nowMinor)}`,
		nowAmount: amount(c.nowMinor),
		peak: extreme(msOf(c.peak?.at), c.peak?.amountMinor),
		trough: extreme(msOf(c.trough?.at), c.trough?.amountMinor),
		worked:
			`Each dose is assumed to be absorbed and then cleared at steady rates, using two published averages ` +
			`for ${c.name}: a half-life of ${c.halfLifeHours} hours and a time to peak of ${c.timeToPeakHours} hours.`,
		source,
		points,
		doses: c.doses.map((d) => msOf(d.at) ?? 0),
		markers: [],
		planned: c.planned.map((p) => ({
			at: msOf(p.at) ?? 0,
			text: `${number ? `${c.name} · ` : ''}${day(msOf(p.at) ?? 0)}: about ${amount(p.levelMinor)} if you take ${amount(
				Number(p.amountMinor)
			)} on time`
		})),
		highest
	};
}

/** levelView turns a LevelSeries into the page's numbers; null when there is no series. */
export function levelView(s: LevelSeries | undefined, zone: string): LevelView | null {
	if (!s) return null;
	return {
		zone,
		from: msOf(s.from) ?? 0,
		to: msOf(s.to) ?? 0,
		now: msOf(s.now) ?? 0,
		curves: s.curves.map((c, i) => curveView(c, zone, s.catalogVersion, s.curves.length > 1 ? i + 1 : 0)),
		disclaimer: s.disclaimer,
		customDisclaimer: s.customDisclaimer,
		withoutValues: s.medicationIdsWithoutValues,
		percent: s.curves.length > 1
	};
}

/** The side-effect overlay as the page shows it: a line per entry and the counts by third of each curve's interval. */
export type SideEffectsView = {
	list: { id: string; text: string }[];
	thirds: { curve: string; rows: { effect: string; text: string }[] }[];
};

/** sideEffectsView lists the entries and their thirds, and fills each curve's markers from the entries sitting on it. */
export function sideEffectsView(
	s: LevelSideEffects | undefined,
	curves: CurveView[],
	names: Map<string, string>,
	zone: string
): SideEffectsView {
	const list: SideEffectsView['list'] = [];
	for (const e of s?.entries ?? []) {
		if (!e.sideEffect) continue;
		const v = sideEffectView(e.sideEffect, names, zone);
		list.push({
			id: v.id,
			text: `${dayLabel(msOf(e.sideEffect.occurredAt) ?? 0, Date.now(), zone)} ${v.text}`
		});
		curves
			.find((c) => c.key === e.curveKey)
			?.markers.push({
				at: msOf(e.sideEffect.occurredAt) ?? 0,
				value: e.levelMinor
			});
	}
	const thirds = (s?.thirds ?? []).flatMap((t) => {
		const curve = curves.find((c) => c.key === t.curveKey);
		if (!curve) return [];
		return [
			{
				curve: curve.name,
				rows: t.effects.map((r) => ({
					effect: effectLabel(r.effect, r.name),
					text: `early ${r.early} · middle ${r.middle} · late ${r.late}`
				}))
			}
		];
	});
	return { list, thirds };
}
