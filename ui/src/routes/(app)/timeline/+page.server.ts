import { toHttpError } from '@hom3lab/tenant-kit-server';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { EntryType } from '../../../lib/gen/glpbuddy/v1/glpbuddy_pb.js';
import { glp, profileOrRedirect } from '../../../lib/server/glp.js';
import { dayTotalsView, intakeView } from '../../../lib/server/intakes.js';
import {
	doseView,
	localFields,
	medications,
	namesOf,
	zonedToMs,
	type DoseView
} from '../../../lib/server/records.js';
import { skippedView } from '../../../lib/server/schedules.js';
import { sideEffectView } from '../../../lib/server/sideEffects.js';
import { weightView } from '../../../lib/server/weights.js';
import { waterUnitName } from '../../../lib/intake.js';
import { weightUnitName } from '../../../lib/weight.js';
import type { PageServerLoad } from './$types';

const RANGES = ['7d', '30d', 'custom'] as const;
/** The kinds the Show filter picks, as the URL names them (P4: none picked shows every kind). */
const KINDS = [
	{ value: 'dose', label: 'Doses', type: EntryType.DOSE },
	{ value: 'weight', label: 'Weight', type: EntryType.WEIGHT },
	{ value: 'side_effect', label: 'Side effects', type: EntryType.SIDE_EFFECT },
	{ value: 'intake', label: 'Intake', type: EntryType.INTAKE }
] as const;
type Range = (typeof RANGES)[number];

/** The date days after date ("2026-12-15"). */
const addDays = (date: string, days: number) => {
	const [y, m, d] = date.split('-').map(Number);
	return new Date(Date.UTC(y, m - 1, d + days)).toISOString().slice(0, 10);
};
const isDate = (v: string | null): v is string => !!v && /^\d{4}-\d{2}-\d{2}$/.test(v) && !Number.isNaN(Date.parse(v));

// The timeline (the timeline page spec): one range of the person's entries, grouped by day in their time zone,
// newest first, a page at a time. The URL holds the range, its dates and the page token only.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	const zone = profile.timeZone;
	const unit = weightUnitName(profile.weightUnit);
	const water = waterUnitName(profile.waterUnit);
	const q = event.url.searchParams;
	const picked = KINDS.filter((k) => q.getAll('types').includes(k.value));
	const range: Range = (RANGES as readonly string[]).includes(q.get('range') ?? '') ? (q.get('range') as Range) : '30d';
	const today = localFields(Date.now(), zone).date;
	let fromDate = addDays(today, range === '7d' ? -6 : -29);
	let toDate = '';
	if (range === 'custom') {
		fromDate = isDate(q.get('from')) ? (q.get('from') as string) : fromDate;
		toDate = isDate(q.get('to')) ? (q.get('to') as string) : today;
	}
	const from = zonedToMs(fromDate, '00:00', zone);
	const to = toDate ? zonedToMs(addDays(toDate, 1), '00:00', zone) : null;
	const meds = await medications(event, zone);
	const names = namesOf(meds);
	try {
		const res = await glp(event).getTimeline({
			from: from === null ? undefined : timestampFromMs(from),
			to: to === null ? undefined : timestampFromMs(to),
			types: picked.map((k) => k.type),
			pageToken: q.get('page') ?? ''
		});
		type Row =
			| (DoseView & { kind: 'dose' })
			| (ReturnType<typeof skippedView> & { kind: 'skipped' })
			| (ReturnType<typeof weightView> & { kind: 'weight' })
			| (ReturnType<typeof sideEffectView> & { kind: 'side_effect' })
			| (Omit<ReturnType<typeof intakeView>, 'kind'> & { kind: 'intake' });
		const days: { day: string; label: string; rows: Row[]; total?: ReturnType<typeof dayTotalsView> }[] = [];
		for (const e of res.entries) {
			let row: Row;
			if (e.entry.case === 'dose') row = { kind: 'dose', ...doseView(e.entry.value, names, zone) };
			else if (e.entry.case === 'skipped') row = { kind: 'skipped', ...skippedView(e.entry.value, names, zone) };
			else if (e.entry.case === 'weight') row = { kind: 'weight', ...weightView(e.entry.value, unit, zone) };
			else if (e.entry.case === 'sideEffect')
				row = { kind: 'side_effect', ...sideEffectView(e.entry.value, names, zone) };
			else if (e.entry.case === 'intake') row = { ...intakeView(e.entry.value, water, zone), kind: 'intake' };
			else continue;
			if (days.at(-1)?.day !== row.day) days.push({ day: row.day, label: row.dayLabel, rows: [] });
			days.at(-1)?.rows.push(row);
		}
		for (const t of res.dayTotals) {
			const day = days.find((d) => d.day === t.date);
			if (day) day.total = dayTotalsView(t, undefined, water);
		}
		let ever = days.length > 0;
		if (!ever) ever = (await glp(event).getTimeline({ pageSize: 1 })).entries.length > 0;
		const older = new URLSearchParams({ range });
		for (const k of picked) older.append('types', k.value);
		if (range === 'custom') {
			older.set('from', fromDate);
			older.set('to', toDate);
		}
		if (res.nextPageToken) older.set('page', res.nextPageToken);
		return {
			zone,
			range,
			from: fromDate,
			to: toDate || today,
			days,
			ever,
			older: res.nextPageToken ? `?${older}` : '',
			kinds: KINDS.map((k) => ({ value: k.value, label: k.label, checked: picked.length === 0 || picked.includes(k) })),
			typesQuery: picked.map((k) => `&types=${k.value}`).join(''),
			canLog: meds.some((m) => !m.archived)
		};
	} catch (err) {
		throw toHttpError(err);
	}
};
