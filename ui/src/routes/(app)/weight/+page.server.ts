import { toHttpError } from '@hom3lab/tenant-kit-server';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { WeightRange } from '../../../lib/gen/glpbuddy/v1/glpbuddy_pb.js';
import { formatShortDay } from '../../../lib/dates.js';
import { formatAmount } from '../../../lib/dose.js';
import { formatBand, formatChange, formatMass, plotValue, weightUnitName } from '../../../lib/weight.js';
import { freshProfile, glp, profileOrRedirect, settingsOf } from '../../../lib/server/glp.js';
import { formatDate, msOf, zonedToMs } from '../../../lib/server/records.js';
import { massView, standing, weightView } from '../../../lib/server/weights.js';
import { redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';

const RANGES = [
	{ value: 'week', label: '1 week', range: WeightRange.WEEK },
	{ value: 'month', label: '1 month', range: WeightRange.MONTH },
	{ value: '3m', label: '3 months', range: WeightRange.THREE_MONTHS },
	{ value: '6m', label: '6 months', range: WeightRange.SIX_MONTHS },
	{ value: 'start', label: 'Since the start', range: WeightRange.SINCE_START }
] as const;

const addDays = (date: string, days: number) => {
	const [y, m, d] = date.split('-').map(Number);
	return new Date(Date.UTC(y, m - 1, d + days)).toISOString().slice(0, 10);
};
const dateLabel = (date: string) => formatDate(Date.parse(`${date}T12:00:00Z`), 'UTC');

/** The range and medication a request's URL asks for, as a query string without "?"; nothing else is kept. */
const viewOf = (q: URLSearchParams) => {
	const view = new URLSearchParams();
	const range = RANGES.find((r) => r.value === q.get('range'));
	if (range) view.set('range', range.value);
	const medication = q.get('medication');
	if (medication) view.set('medication', medication);
	return view.toString();
};

// The weight page (the weight page spec): the chart of a range, its numbers as text and a
// table, and the range's entries. The URL holds the range, the medication colouring it and the page token only.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	const zone = profile.timeZone;
	const unit = weightUnitName(profile.weightUnit);
	const q = event.url.searchParams;
	const range = RANGES.find((r) => r.value === q.get('range')) ?? RANGES[1];
	let meds;
	try {
		meds = (await glp(event).listMedications({ includeArchived: true })).medications;
	} catch (err) {
		throw toHttpError(err);
	}
	// The selector offers the active medications with a dose, earliest first dose first (design spec 9.2).
	const dosed = meds
		.filter((m) => !m.archived && m.firstDoseAt)
		.sort((a, b) => (msOf(a.firstDoseAt) ?? 0) - (msOf(b.firstDoseAt) ?? 0))
		.map((m) => ({ id: m.id, name: m.name }));
	const asked = dosed.some((m) => m.id === q.get('medication')) ? (q.get('medication') as string) : '';
	try {
		const s = await glp(event).getWeightSeries({ range: range.range, medicationId: asked });
		const from = zonedToMs(s.fromDate, '00:00', zone);
		const to = zonedToMs(addDays(s.toDate, 1), '00:00', zone);
		const [list, ever] = await Promise.all([
			glp(event).listWeights({
				from: from === null ? undefined : timestampFromMs(from),
				to: to === null ? undefined : timestampFromMs(to),
				pageToken: q.get('page') ?? ''
			}),
			glp(event).listWeights({ pageSize: 1 })
		]);
		const medName = meds.find((m) => m.id === s.medicationId)?.name ?? '';
		const amountOf = (minor: bigint) => formatAmount(minor, s.unit);
		// A change with no weight since is in the legend too: the chart may have no room for its label.
		const amountsMinor = [
			...new Set([...s.days.map((d) => d.doseAmountMinor), ...s.doseChanges.map((c) => c.amountMinor)].filter((a) => a > 0n))
		].sort((a, b) => (a < b ? -1 : a > b ? 1 : 0));
		// The table's heading carries the unit; stones and pounds are two numbers, so their cells keep it.
		const tableUnit = unit === 'st_lb' ? '' : unit;
		const inTable = (text: string) => (tableUnit ? text.slice(0, -tableUnit.length - 1) : text);
		const days = s.days.map((d) => {
			const weight = massView(d.weight) ?? { grams: 0, centiPounds: 0 };
			const trend = massView(d.trend) ?? { grams: 0, centiPounds: 0 };
			return {
				date: d.date,
				label: formatShortDay(d.date, zone),
				weight: inTable(formatMass(weight, unit)),
				trend: inTable(formatMass(trend, unit, false)),
				dose: d.doseAmountMinor > 0n ? amountOf(d.doseAmountMinor) : '',
				value: plotValue(weight, unit),
				trendValue: plotValue(trend, unit),
				rank: amountsMinor.indexOf(d.doseAmountMinor)
			};
		});
		const goal = massView(s.goal);
		const distance = massView(s.goalDistance);
		const change = massView(s.change);
		const perWeek = massView(s.changePerWeek);
		const low = massView(s.band?.low);
		const high = massView(s.band?.high);
		const band = low && high ? formatBand(low, high, unit) : '';
		const where = s.band ? standing(s.band, unit) : null;
		const maintenancePerWeek = massView(s.maintenanceChangePerWeek);
		const view = viewOf(q);
		const keep = (extra: Record<string, string>) => {
			const p = new URLSearchParams({ range: range.value });
			if (asked) p.set('medication', asked);
			for (const [k, v] of Object.entries(extra)) p.set(k, v);
			return `?${p}`;
		};
		return {
			zone,
			unit,
			ranges: RANGES.map((r) => ({ value: r.value, label: r.label, href: `?${new URLSearchParams({ range: r.value, ...(asked ? { medication: asked } : {}) })}` })),
			range: range.value,
			medications: dosed,
			medicationId: s.medicationId,
			chart: {
				from: s.fromDate,
				to: s.toDate,
				label: `Weight from ${dateLabel(s.fromDate)} to ${dateLabel(s.toDate)}${medName ? `, coloured by the dose of ${medName} in effect` : ''}${band ? `, with the band ${band}` : ''}`,
				days: days.map((d) => ({ date: d.date, value: d.value, trend: d.trendValue, rank: d.rank })),
				amounts: amountsMinor.map(amountOf),
				coloured: s.medicationId !== '',
				changes: s.doseChanges.map((c) => ({ date: c.date, label: amountOf(c.amountMinor) })),
				band: low && high ? { low: plotValue(low, unit), high: plotValue(high, unit), label: `Band ${band}` } : null,
				goal: goal && !band ? { value: plotValue(goal, unit), label: `Goal ${formatMass(goal, unit)}` } : null
			},
			days,
			tableUnit,
			change: band
				? change
					? maintenancePerWeek && profile.maintenance
						? `${formatChange(change, unit)} · ${formatChange(maintenancePerWeek, unit)} per week since ${profile.maintenance.since}`
						: formatChange(change, unit)
					: ''
				: change && perWeek
					? `${formatChange(change, unit)} · ${formatChange(perWeek, unit)} per week`
					: '',
			offer: s.maintenanceOffer,
			dismiss: `?${view ? `${view}&` : ''}/dismiss`,
			maintenance: where?.text ?? '',
			goal: !band && goal && distance ? `${formatMass(distance, unit, false)} to your goal of ${formatMass(goal, unit)}` : '',
			bmi: s.bmiTenths > 0 ? (s.bmiTenths / 10).toFixed(1) : '',
			entries: list.weights.map((w) => weightView(w, unit, zone)),
			older: list.nextPageToken ? keep({ page: list.nextPageToken }) : '',
			ever: ever.weights.length > 0
		};
	} catch (err) {
		throw toHttpError(err);
	}
};

export const actions: Actions = {
	// "Not now": the offer is dismissed for good; every other setting is sent again from a read made now.
	dismiss: async (event) => {
		const fresh = settingsOf(await freshProfile(event));
		try {
			await glp(event).updateProfile({ settings: { ...fresh, maintenanceOfferDismissed: true } });
		} catch (err) {
			throw toHttpError(err);
		}
		const view = viewOf(event.url.searchParams);
		redirect(303, view ? `/weight?${view}` : '/weight');
	}
};
