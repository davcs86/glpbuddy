import { Code, ConnectError } from '@connectrpc/connect';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import { waterUnitName } from '../../../lib/intake.js';
import { weightUnitName } from '../../../lib/weight.js';
import { glp, profileOrRedirect } from '../../../lib/server/glp.js';
import { INSIGHTS_RANGES, INSIGHTS_SENTENCE, insightsView } from '../../../lib/server/insights.js';
import { localFields, msOf } from '../../../lib/server/records.js';
import type { PageServerLoad } from './$types';

const addDays = (date: string, days: number) => {
	const [y, m, d] = date.split('-').map(Number);
	return new Date(Date.UTC(y, m - 1, d + days)).toISOString().slice(0, 10);
};
const isDate = (v: string | null): v is string => !!v && /^\d{4}-\d{2}-\d{2}$/.test(v) && !Number.isNaN(Date.parse(v));

/** What the person reads for each refusal of GetInsights. */
const REFUSALS: Record<string, string> = {
	insights_range: 'Choose a start on or before the end, at most 10 years apart.',
	insights_too_large: 'This range holds too many entries to summarise. Choose a shorter range.'
};

// Insights (the insights page spec): progress by dose and by site, side effects by month and weekly intake averages
// for a range. The URL holds the range, a custom range's dates and the medication only.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	const zone = profile.timeZone;
	const q = event.url.searchParams;
	const range = INSIGHTS_RANGES.find((r) => r.value === q.get('range')) ?? INSIGHTS_RANGES[0];
	const today = localFields(Date.now(), zone).date;
	const from = range.value === 'custom' && isDate(q.get('from')) ? (q.get('from') as string) : addDays(today, -90);
	const to = range.value === 'custom' && isDate(q.get('to')) ? (q.get('to') as string) : today;
	let meds;
	try {
		meds = (await glp(event).listMedications({ includeArchived: true })).medications;
	} catch (err) {
		throw toHttpError(err);
	}
	// The selector lists every medication with a dose, earliest first dose first.
	const dosed = meds
		.filter((m) => m.firstDoseAt)
		.sort((a, b) => (msOf(a.firstDoseAt) ?? 0) - (msOf(b.firstDoseAt) ?? 0))
		.map((m) => ({ id: m.id, name: m.name }));
	const asked = dosed.some((m) => m.id === q.get('medication')) ? (q.get('medication') as string) : '';
	const keep = (value: string) => {
		const p = new URLSearchParams({ range: value });
		if (value === 'custom') {
			p.set('from', from);
			p.set('to', to);
		}
		if (asked) p.set('medication', asked);
		return `?${p}`;
	};
	const page = {
		sentence: INSIGHTS_SENTENCE,
		range: range.value,
		ranges: INSIGHTS_RANGES.map((r) => ({ value: r.value, label: r.label, href: keep(r.value) })),
		from,
		to,
		medications: dosed
	};
	try {
		const res = await glp(event).getInsights({
			range: range.range,
			fromDate: range.value === 'custom' ? from : '',
			toDate: range.value === 'custom' ? to : '',
			medicationId: asked
		});
		return {
			...page,
			refusal: '',
			medicationId: res.medicationId,
			...insightsView(res, {
				weightUnit: weightUnitName(profile.weightUnit),
				water: waterUnitName(profile.waterUnit),
				today,
				names: new Map(meds.map((m) => [m.id, m.name]))
			})
		};
	} catch (err) {
		const word = err instanceof ConnectError && err.code === Code.InvalidArgument ? REFUSALS[err.rawMessage] : undefined;
		if (!word) throw toHttpError(err);
		return { ...page, refusal: word, medicationId: asked, byDose: [], showWeights: false, sites: null, months: [], weeks: [] };
	}
};
