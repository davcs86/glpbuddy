import type { LevelCurve, LevelSeries } from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import { formatLevel } from '../level.js';
import { formatDate, msOf } from './records.js';

/** A highest or lowest estimate: the amount in the medication's unit and the day it falls on. */
export type ExtremeView = { amount: string; on: string };

/** One curve as the level page and Home's card show it: its numbers as text, and the points the SVG draws. */
export type CurveView = {
	key: string;
	name: string;
	unit: string;
	slot: number;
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
	planned: { at: number; text: string }[];
	highest: number;
};

/** The level series as a page shows it, with the fixed sentences of design spec 8.4. */
export type LevelView = {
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

function curveView(c: LevelCurve, zone: string, version: number): CurveView {
	const points = c.samples.map((s) => ({ at: msOf(s.at) ?? 0, value: s.amountMinor, planned: s.planned }));
	const highest = points.reduce((hi, p) => Math.max(hi, p.value), 0);
	const amount = (minor: number) => formatLevel(minor, c.unit);
	const extreme = (at: number | undefined, value: number | undefined): ExtremeView | null =>
		at === undefined || value === undefined ? null : { amount: amount(value), on: formatDate(at, zone) };
	const source = c.custom
		? 'Your own values.'
		: `Source: ${c.halfLifeCitation?.document ?? ''}, ${c.halfLifeCitation?.section ?? ''}, revised ${
				c.halfLifeCitation?.revised ?? ''
			}. Catalogue version ${version}.`;
	return {
		key: c.key,
		name: c.name,
		unit: c.unit,
		slot: c.colourSlot,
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
		planned: c.planned.map((p) => ({
			at: msOf(p.at) ?? 0,
			text: `${formatDate(msOf(p.at) ?? 0, zone)}: about ${amount(p.levelMinor)} if you take ${amount(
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
		from: msOf(s.from) ?? 0,
		to: msOf(s.to) ?? 0,
		now: msOf(s.now) ?? 0,
		curves: s.curves.map((c) => curveView(c, zone, s.catalogVersion)),
		disclaimer: s.disclaimer,
		customDisclaimer: s.customDisclaimer,
		withoutValues: s.medicationIdsWithoutValues,
		percent: s.curves.length > 1
	};
}
