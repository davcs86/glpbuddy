import type { Dose, NextDose, Occurrence, Schedule } from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import { formatAmount, formatNumber, parseAmount } from '../dose.js';
import {
	MAX_DATE,
	MAX_INTERVAL_DAYS,
	MAX_SCHEDULE_STEPS,
	MAX_SECOND_REMINDER_HOURS,
	MAX_STEP_DOSES,
	MIN_DATE
} from '../glp.js';
import { clock, dayHeading, dayLabel, when } from '@hom3lab/tenant-kit-ui';
import { formatDay, localFields, msOf, zonedToMs } from './records.js';

const HOUR = 3_600_000;
const DAY = 24 * HOUR;

const weekday = (ms: number, zone: string) =>
	new Intl.DateTimeFormat('en-GB', { timeZone: zone, weekday: 'long' }).format(ms);

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`;

/** "in 2 days 4 hours", "in 5 hours", "in less than an hour". */
export function countdown(ms: number): string {
	const days = Math.floor(ms / DAY);
	const hours = Math.floor((ms % DAY) / HOUR);
	if (days === 0 && hours === 0) return 'in less than an hour';
	return `in ${[days ? plural(days, 'day') : '', hours ? plural(hours, 'hour') : ''].filter(Boolean).join(' ')}`;
}

/** "Due Monday 09:00 · in 2 days 4 hours", or "Due since Monday 09:00" once it is due; from seven calendar days on,
 * ahead or behind, with its date: "Due Saturday 2 January 08:00 · in 9 days 21 hours". */
export function dueLine(due: number, now: number, zone: string): string {
	const day = (ms: number) => Date.parse(localFields(ms, zone).date);
	const near = Math.abs(day(due) - day(now)) < 7 * DAY;
	const at = `${near ? weekday(due, zone) : formatDay(due, zone)} ${clock(due, zone)}`;
	return due > now ? `Due ${at} · ${countdown(due - now)}` : `Due since ${at}`;
}

/** "every 7 days", "every day". */
export const every = (days: number) => (days === 1 ? 'every day' : `every ${days} days`);

/** A medication's next dose as Home and Medications show it. */
export type NextDoseView = {
	medicationId: string;
	name: string;
	scheduled: boolean;
	paused: boolean;
	/** "0.25 mg every 7 days": the current step's amount. */
	plan: string;
	next: { id: string; amount: string; line: string; late: boolean; date: string } | null;
};

export function nextDoseViews(list: NextDose[], names: Map<string, string>, zone: string, now: number): NextDoseView[] {
	return list.map((n) => {
		const due = msOf(n.next?.dueAt);
		return {
			medicationId: n.medicationId,
			name: names.get(n.medicationId) ?? '',
			scheduled: n.scheduled,
			paused: n.paused,
			plan: n.scheduled ? `${formatAmount(n.amountMinor, n.unit)} ${every(n.intervalDays)}` : '',
			next:
				n.next && due !== undefined
					? {
							id: n.next.id,
							amount: formatAmount(n.next.plannedAmountMinor, n.next.unit),
							line: dueLine(due, now, zone),
							late: due <= now,
							date: dayLabel(due, now, zone)
						}
					: null
		};
	});
}

/** How far a dose is from the due time it settles: "3 days later", "1 day earlier". */
export function lateWords(dose: Dose): string {
	const taken = msOf(dose.takenAt) ?? 0;
	const due = msOf(dose.settles?.dueAt) ?? taken;
	const days = Math.max(1, Math.round(Math.abs(taken - due) / DAY));
	return `${plural(days, 'day')} ${taken > due ? 'later' : 'earlier'}`;
}

/** A pending question as Home lists it. */
export type LateRowView = { id: string; medication: string; date: string; words: string };

export const lateRow = (d: Dose, names: Map<string, string>, zone: string): LateRowView => ({
	id: d.id,
	medication: names.get(d.medicationId) ?? '',
	date: dayLabel(msOf(d.takenAt) ?? 0, Date.now(), zone),
	words: lateWords(d)
});

/** A scheduled dose as the timeline and Home list it when it was skipped. */
export const skippedView = (o: Occurrence, names: Map<string, string>, zone: string) => {
	const ms = msOf(o.dueAt) ?? 0;
	const local = localFields(ms, zone);
	return {
		id: o.id,
		medication: names.get(o.medicationId) ?? '',
		amount: formatAmount(o.plannedAmountMinor, o.unit),
		time: local.time,
		day: local.date,
		dayLabel: dayHeading(ms, Date.now(), zone),
		when: when(ms, Date.now(), zone)
	};
};

export type ScheduleValues = {
	interval: string;
	start: string;
	time: string;
	steps: { amount: string; doses: string }[];
	step: string;
	taken: string;
	remind: boolean;
	second: string;
};

/** The form's values for a saved schedule. */
export function scheduleValues(s: Schedule, unit: string): ScheduleValues {
	return {
		interval: String(s.intervalDays),
		start: s.anchorDate,
		time: s.clockTime,
		steps: s.steps.map((st) => ({
			amount: formatNumber(st.amountMinor, unit),
			doses: st.doses ? String(st.doses) : ''
		})),
		step: String(s.position?.step ?? 1),
		taken: String(s.position?.taken ?? 0),
		remind: s.remind,
		second: s.secondReminderHours ? String(s.secondReminderHours) : ''
	};
}

/** "Step 2, dose 3 of 4"; on the open-ended last step "Step 3, dose 5". */
export function positionWords(s: Schedule): string {
	const step = s.position?.step ?? 1;
	const dose = (s.position?.taken ?? 0) + 1;
	const of = s.steps[step - 1]?.doses ?? 0;
	return `Step ${step}, dose ${dose}${of ? ` of ${of}` : ''}`;
}

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v : '';
};

const whole = (v: string, min: number, max: number) => {
	const n = /^\d{1,4}$/.test(v.trim()) ? Number(v.trim()) : NaN;
	return n >= min && n <= max ? n : null;
};

/** Reads the schedule form. "Add a step" (intent=add_step) answers the values with one more step; else the values
 * are checked and, when they hold, become the request. */
export function readScheduleForm(form: FormData, unit: string, zone: string) {
	const count = Math.min(whole(text(form, 'steps'), 1, MAX_SCHEDULE_STEPS) ?? 1, MAX_SCHEDULE_STEPS);
	const values: ScheduleValues = {
		interval: text(form, 'interval').trim(),
		start: text(form, 'start'),
		time: text(form, 'time'),
		steps: Array.from({ length: count }, (_, i) => ({
			amount: text(form, `amount_${i}`).trim(),
			doses: text(form, `doses_${i}`).trim()
		})),
		step: text(form, 'step'),
		taken: text(form, 'taken').trim(),
		remind: text(form, 'remind') === 'on',
		second: text(form, 'second').trim()
	};
	if (text(form, 'intent') === 'add_step') {
		if (values.steps.length < MAX_SCHEDULE_STEPS) values.steps.push({ amount: '', doses: '' });
		return { values, errors: {} as Record<string, string>, adding: true, request: undefined };
	}
	const errors: Record<string, string> = {};
	const interval = whole(values.interval, 1, MAX_INTERVAL_DAYS);
	if (interval === null) errors.interval = `Enter a whole number of days from 1 to ${MAX_INTERVAL_DAYS}`;
	const at = zonedToMs(values.start, values.time, zone);
	if (!/^\d{4}-\d{2}-\d{2}$/.test(values.start) || zonedToMs(values.start, '00:00', zone) === null)
		errors.start = 'Enter a date';
	else if (values.start < MIN_DATE || values.start > MAX_DATE) errors.start = 'Enter a date from 2000 to 2100';
	else if (at === null) errors.time = 'Enter a time';
	const filled = values.steps.map((s, i) => ({ ...s, i })).filter((s) => s.amount !== '');
	if (filled.length === 0) errors.amount_0 = 'Enter the amount of the first step';
	const enter = unit === 'mcg' ? 'Enter a whole amount, like 250' : 'Enter an amount, like 0.25';
	const steps = filled.map((s, n) => {
		const amount = parseAmount(s.amount, unit);
		if (amount === null) errors[`amount_${s.i}`] = enter;
		const last = n === filled.length - 1;
		const doses = last ? 0 : whole(s.doses, 1, MAX_STEP_DOSES);
		if (doses === null) errors[`doses_${s.i}`] = `Enter a whole number of doses from 1 to ${MAX_STEP_DOSES}`;
		return { amountMinor: amount ?? 0n, doses: doses ?? 0 };
	});
	// The step chosen names its row; empty rows are not steps, and one of them cannot be where the person is.
	const row = Math.min(whole(values.step, 1, MAX_SCHEDULE_STEPS) ?? 1, count) - 1;
	const step = filled.findIndex((s) => s.i === row) + 1;
	if (step === 0 && filled.length > 0) errors[`amount_${row}`] = enter;
	const taken = whole(values.taken === '' ? '0' : values.taken, 0, MAX_STEP_DOSES);
	if (taken === null) errors.taken = `Enter a whole number from 0 to ${MAX_STEP_DOSES}`;
	const most = Math.min(MAX_SECOND_REMINDER_HOURS, (interval ?? MAX_INTERVAL_DAYS) * 24 - 1);
	const second = values.second === '' ? 0 : whole(values.second, 1, most);
	if (second === null) errors.second = `Enter hours from 1 to ${most}, or leave it empty`;
	const ok = Object.keys(errors).length === 0;
	return {
		values,
		errors,
		adding: false,
		request: ok
			? {
					intervalDays: interval ?? 0,
					anchorDate: values.start,
					clockTime: values.time,
					steps,
					position: { step, taken: taken ?? 0 },
					remind: values.remind,
					secondReminderHours: second ?? 0
				}
			: undefined
	};
}
