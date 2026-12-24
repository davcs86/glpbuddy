import { timestampDate, type Timestamp } from '@bufbuild/protobuf/wkt';
import type { RequestEvent } from '@sveltejs/kit';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import {
	EntrySource,
	Route,
	Site,
	type Dose,
	type GetSitesResponse,
	type Medication
} from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import { formatShortDay, type When } from '../dates.js';
import { formatAmount, formatNumber, routeWord, SITES, siteLabel, type SiteView } from '../dose.js';
import { FUTURE_TOLERANCE_MS } from './constants.js';
import { glp, zones } from './glp.js';

// Times are shown and typed in the person's own time zone (design spec 6.1), in en-GB order ("15 Dec 2026").

function parts(ms: number, zone: string) {
	const p = new Intl.DateTimeFormat('en-US', {
		timeZone: zone,
		hourCycle: 'h23',
		year: 'numeric',
		month: '2-digit',
		day: '2-digit',
		hour: '2-digit',
		minute: '2-digit',
		second: '2-digit'
	}).formatToParts(new Date(ms));
	const n = (type: string) => Number(p.find((x) => x.type === type)?.value);
	return { y: n('year'), mo: n('month'), d: n('day'), h: n('hour'), mi: n('minute'), s: n('second') };
}

/** The zone's offset from UTC at ms, in ms. */
function offset(ms: number, zone: string) {
	const p = parts(ms, zone);
	return Date.UTC(p.y, p.mo - 1, p.d, p.h, p.mi, p.s) - Math.floor(ms / 1000) * 1000;
}

/** The instant of a wall-clock date ("2026-12-15") and time ("08:10") in zone, or null when they are not one. */
export function zonedToMs(date: string, time: string, zone: string): number | null {
	const dm = date.match(/^(\d{4})-(\d{2})-(\d{2})$/);
	const tm = time.match(/^(\d{2}):(\d{2})$/);
	if (!dm || !tm) return null;
	const [y, mo, d, h, mi] = [dm[1], dm[2], dm[3], tm[1], tm[2]].map(Number);
	if (mo < 1 || mo > 12 || d < 1 || d > 31 || h > 23 || mi > 59) return null;
	const guess = Date.UTC(y, mo - 1, d, h, mi);
	if (new Date(guess).getUTCDate() !== d) return null;
	const first = guess - offset(guess, zone);
	const second = guess - offset(first, zone);
	const got = localFields(second, zone);
	if (got.date === date && got.time === time) return second;
	// A time a spring-forward skips: read with the offset before the change, so it lands just after it on that day
	// (as the API's schedule.Date.At does).
	const day = 86_400_000;
	return guess - Math.min(offset(guess - day, zone), offset(guess + day, zone));
}

const pad = (n: number) => String(n).padStart(2, '0');

/** The wall-clock date and time of ms in zone, as the date and time fields hold them. */
export function localFields(ms: number, zone: string) {
	const p = parts(ms, zone);
	return { date: `${p.y}-${pad(p.mo)}-${pad(p.d)}`, time: `${pad(p.h)}:${pad(p.mi)}` };
}

/** A new entry's date and time: now. */
export const whenNow = (zone: string): When => ({ ...localFields(Date.now(), zone), zone, at: '' });

/** A stored entry's date and time. */
export const whenOf = (ms: number, zone: string): When => ({ ...localFields(ms, zone), zone, at: String(ms) });

/**
 * Reads and checks an entry's date and time in the zone they were drawn in; a page that posts none has the profile's.
 * Fields left as drawn keep their instant: its seconds, and its side of a clock change.
 */
export function readWhen(form: FormData, profileZone: string): { when: When; at: number; error?: string } {
	const text = (name: string) => String(form.get(name) ?? '').trim();
	const when = { date: text('date'), time: text('time'), zone: text('when_zone'), at: text('when_at') };
	if (!form.has('when_zone')) when.zone = profileZone;
	else if (when.zone !== profileZone && !zones().includes(when.zone))
		// What was typed in an unknown zone means nothing in another, so it is asked for again.
		return { when: { date: '', time: '', zone: profileZone, at: '' }, at: 0, error: 'Enter a date and a time' };
	const drawn = /^\d{1,13}$/.test(when.at) ? Number(when.at) : null;
	const same = drawn === null ? null : localFields(drawn, when.zone);
	const at = same?.date === when.date && same.time === when.time ? drawn : zonedToMs(when.date, when.time, when.zone);
	if (at === null) return { when, at: 0, error: 'Enter a date and a time' };
	if (at > Date.now() + FUTURE_TOLERANCE_MS) return { when, at, error: 'The time can’t be in the future.' };
	if (at < Date.UTC(2000, 0, 1)) return { when, at, error: 'The date can’t be before 2000.' };
	return { when, at };
}

export const formatDate = (ms: number, zone: string) =>
	new Intl.DateTimeFormat('en-GB', { timeZone: zone, day: 'numeric', month: 'short', year: 'numeric' }).format(ms);

export const formatTime = (ms: number, zone: string) =>
	new Intl.DateTimeFormat('en-GB', { timeZone: zone, hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }).format(
		ms
	);

/** A day without its year when that is this year's: "18 Dec", "18 Dec 2025". */
export const formatShortDate = (ms: number, zone: string) => formatShortDay(localFields(ms, zone).date, zone);

/** When an entry was, for a row of a list: "Today 08:10", "Yesterday 08:10", "18 Dec 17:07"; another year is said. */
export function formatWhen(ms: number, zone: string): string {
	const { date, time } = localFields(ms, zone);
	const today = localFields(Date.now(), zone).date;
	if (date === today) return `Today ${time}`;
	if (date === new Date(Date.parse(today) - 86_400_000).toISOString().slice(0, 10)) return `Yesterday ${time}`;
	return `${formatShortDate(ms, zone)} ${time}`;
}

export const formatDay = (ms: number, zone: string) =>
	new Intl.DateTimeFormat('en-GB', { timeZone: zone, weekday: 'long', day: 'numeric', month: 'long' }).format(ms);

export const msOf = (t: Timestamp | undefined) => (t ? timestampDate(t).getTime() : undefined);

/** A site's name in forms and URLs, and back. */
export const siteValue = (s: Site) => SITES[s - 1]?.value ?? '';
export const siteOf = (value: string): Site => {
	const i = SITES.findIndex((s) => s.value === value);
	return i < 0 ? Site.UNSPECIFIED : ((i + 1) as Site);
};

/** A medication as pages show it. */
export type MedicationView = {
	id: string;
	name: string;
	route: 'injection' | 'oral';
	routeWord: string;
	unit: string;
	custom: boolean;
	catalogId: string;
	halfLife: string;
	timeToPeak: string;
	archived: boolean;
	doseCount: number;
	firstDose: string;
	lastDose: string;
	/** The strength given when it was added, as the amount field shows it; empty when none was. */
	strength: string;
};

export function medicationView(m: Medication, zone: string): MedicationView {
	const route = m.route === Route.ORAL ? 'oral' : 'injection';
	const first = msOf(m.firstDoseAt);
	const last = msOf(m.lastDoseAt);
	return {
		id: m.id,
		name: m.name,
		route,
		routeWord: routeWord(route),
		unit: m.unit,
		custom: m.catalogId === '',
		catalogId: m.catalogId,
		halfLife: m.halfLifeHours === undefined ? '' : String(m.halfLifeHours),
		timeToPeak: m.timeToPeakHours === undefined ? '' : String(m.timeToPeakHours),
		archived: m.archived,
		doseCount: m.doseCount,
		firstDose: first === undefined ? '' : formatDate(first, zone),
		lastDose: last === undefined ? '' : formatDate(last, zone),
		strength: m.strengthMinor > 0n ? formatNumber(m.strengthMinor, m.unit) : ''
	};
}

/** A dose as pages show it, with its medication's name. */
export type DoseView = {
	id: string;
	medicationId: string;
	medication: string;
	amount: string;
	amountNumber: string;
	site: string;
	siteLabel: string;
	note: string;
	date: string;
	time: string;
	/** The day it belongs to in the person's zone ("2026-12-15"), and that day's heading. */
	day: string;
	dayLabel: string;
	/** As formatWhen says it. */
	when: string;
	/** Added through MCP. */
	mcp: boolean;
};

export function doseView(d: Dose, names: Map<string, string>, zone: string): DoseView {
	const ms = msOf(d.takenAt) ?? 0;
	const local = localFields(ms, zone);
	const site = siteValue(d.site);
	return {
		id: d.id,
		medicationId: d.medicationId,
		medication: names.get(d.medicationId) ?? '',
		amount: formatAmount(d.amountMinor, d.unit),
		amountNumber: formatNumber(d.amountMinor, d.unit),
		site,
		siteLabel: siteLabel(site),
		note: d.note,
		date: local.date,
		time: local.time,
		day: local.date,
		dayLabel: formatDay(ms, zone),
		when: formatWhen(ms, zone),
		mcp: d.source === EntrySource.MCP
	};
}

/** Every medication of the person's, archived ones included, as plain views. */
export async function medications(event: RequestEvent, zone: string): Promise<MedicationView[]> {
	try {
		const res = await glp(event).listMedications({ includeArchived: true });
		return res.medications.map((m) => medicationView(m, zone));
	} catch (err) {
		throw toHttpError(err);
	}
}

export const namesOf = (meds: MedicationView[]) => new Map(meds.map((m) => [m.id, m.name]));

/** The eight sites as the body map and lists show them. */
export function siteViews(res: GetSitesResponse, zone: string): SiteView[] {
	return res.sites.map((s) => {
		const value = siteValue(s.site) as SiteView['site'];
		const last = msOf(s.lastUsed);
		return {
			site: value,
			label: siteLabel(value),
			enabled: s.enabled,
			lastUsed: last === undefined ? '' : formatDate(last, zone),
			timesUsed: s.timesUsed,
			next: s.site === res.next
		};
	});
}
