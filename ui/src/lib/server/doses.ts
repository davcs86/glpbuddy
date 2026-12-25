import { Code } from '@connectrpc/connect';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { fail, type RequestEvent } from '@sveltejs/kit';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Site, type Dose } from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import { formatAmount, formatNumber, NOT_SURE, parseAmount, type SiteView } from '../dose.js';
import { dayHeading, when } from '@hom3lab/tenant-kit-ui';
import type { When } from '../dates.js';
import { MAX_NOTE } from '../glp.js';
import { PREFILL_DOSES } from './constants.js';
import { codeOf, glp, profileOf } from './glp.js';
import {
	formatDay,
	medications,
	msOf,
	readWhen,
	siteOf,
	siteViews,
	whenNow,
	type MedicationView
} from './records.js';

/** A medication the dose form offers, with the amount it prefills. */
export type DoseMedication = Pick<MedicationView, 'id' | 'name' | 'route' | 'routeWord' | 'unit'> & {
	amount: string;
};

export type DoseValues = {
	medication: string;
	amount: string;
	/** The medication amount is for; without JavaScript another one can be chosen and the amount stays. */
	amountFor: string;
	when: When;
	site: string;
	note: string;
	/** "Don't link". */
	unlinked: boolean;
};

export type DoseFormData = {
	medications: DoseMedication[];
	sites: SiteView[];
	values: DoseValues;
};

/** Each medication's newest dose among doses, newest first: "Last dose today 09:54 · 0.25 mg". */
export function lastDoses(doses: Dose[], zone: string): Record<string, string> {
	const lines: Record<string, string> = {};
	const now = Date.now();
	for (const d of doses) {
		const ms = msOf(d.takenAt) ?? 0;
		const day = dayHeading(ms, now, zone) === 'Today' ? 'today ' : '';
		lines[d.medicationId] ??= `Last dose ${day}${when(ms, now, zone).replace('Yesterday', 'yesterday')} · ${formatAmount(d.amountMinor, d.unit)}`;
	}
	return lines;
}

/**
 * What the dose form needs: the medications it offers (the active ones, and keep's even when archived), each with
 * its last dose's amount, else the strength given when it was added; when their last doses were; and the sites with
 * the suggestion.
 */
export async function doseFormData(
	event: RequestEvent,
	keep?: string
): Promise<{ zone: string; medications: DoseMedication[]; lastDoses: Record<string, string>; sites: SiteView[] }> {
	const { timeZone: zone } = await profileOf(event);
	const all = await medications(event, zone);
	try {
		const [sites, doses] = await Promise.all([
			glp(event).getSites({}),
			glp(event).listDoses({ pageSize: PREFILL_DOSES })
		]);
		const last = new Map<string, string>();
		for (const d of doses.doses) {
			const m = all.find((x) => x.id === d.medicationId);
			if (m && !last.has(m.id)) last.set(m.id, formatNumber(d.amountMinor, m.unit));
		}
		return {
			zone,
			medications: all
				.filter((m) => !m.archived || m.id === keep)
				.map((m) => ({
					id: m.id,
					name: m.name,
					route: m.route,
					routeWord: m.routeWord,
					unit: m.unit,
					amount: last.get(m.id) ?? m.strength
				})),
			lastDoses: lastDoses(doses.doses, zone),
			sites: siteViews(sites, zone)
		};
	} catch (err) {
		throw toHttpError(err);
	}
}

/** What a dose of each medication taken at ms would settle (the dose page spec's "Counts as"), with the planned
 * amount; the dose being edited counts its own link as free. */
export async function matchesFor(
	event: RequestEvent,
	meds: DoseMedication[],
	ms: number,
	zone: string,
	doseId = ''
): Promise<Record<string, { label: string; amount: string }>> {
	try {
		const found = await Promise.all(
			meds.map((m) => glp(event).matchDose({ medicationId: m.id, takenAt: timestampFromMs(ms), doseId }))
		);
		const out: Record<string, { label: string; amount: string }> = {};
		found.forEach((res, i) => {
			const o = res.occurrence;
			if (o)
				out[meds[i].id] = {
					label: `Your dose due ${formatDay(msOf(o.dueAt) ?? 0, zone)}`,
					amount: formatNumber(o.plannedAmountMinor, o.unit)
				};
		});
		return out;
	} catch (err) {
		throw toHttpError(err);
	}
}

/** The fields as typed now, for a new dose: the first medication, its amount, now, the suggested site. */
export function newValues(
	meds: DoseMedication[],
	sites: SiteView[],
	zone: string,
	chosen: string | null
): DoseValues {
	const med = meds.find((m) => m.id === chosen) ?? meds[0];
	return {
		medication: med?.id ?? '',
		amount: med?.amount ?? '',
		amountFor: med?.id ?? '',
		when: whenNow(zone),
		site: med?.route === 'injection' ? (sites.find((s) => s.next)?.site ?? '') : '',
		note: '',
		unlinked: false
	};
}

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v : '';
};

/**
 * Reads and checks the dose form; a refusal carries every value and a message per field. An amount drawn for another
 * medication is refused: one left as drawn gives way to ownAmount, the one the form draws for the medication chosen.
 */
export async function readDoseForm(
	form: FormData,
	meds: DoseMedication[],
	zone: string,
	ownAmount: (m: DoseMedication) => string | Promise<string> = (m) => m.amount
) {
	const when = readWhen(form, zone);
	const values: DoseValues = {
		medication: text(form, 'medication'),
		amount: text(form, 'amount').trim(),
		amountFor: text(form, 'amount_for') || text(form, 'medication'),
		when: when.when,
		site: text(form, 'site'),
		note: text(form, 'note'),
		unlinked: text(form, 'unlinked') === 'on'
	};
	const errors: Record<string, string> = {};
	const med = meds.find((m) => m.id === values.medication);
	if (!med) errors.medication = 'Choose a medication';
	const forAnother = med !== undefined && values.amountFor !== med.id;
	if (forAnother) {
		if (values.amount === text(form, 'amount_drawn')) values.amount = await ownAmount(med);
		values.amountFor = med.id;
	}
	const amount = med ? parseAmount(values.amount, med.unit) : null;
	if (med && amount === null)
		errors.amount = med.unit === 'mcg' ? 'Enter a whole amount, like 250' : 'Enter an amount, like 0.25';
	else if (forAnother) errors.amount = `Check the amount. It is now for ${med.name}, in ${med.unit}.`;
	if (when.error) errors.when = when.error;
	// A pill takes no site; the one chosen before it goes back to the form with a refusal.
	const site = med?.route === 'injection' ? values.site : '';
	if (site !== '' && site !== NOT_SURE && siteOf(site) === Site.UNSPECIFIED) errors.site = 'Choose a site';
	if ([...values.note].length > MAX_NOTE) errors.note = `At most ${MAX_NOTE} characters`;
	const ok = Object.keys(errors).length === 0;
	return {
		values,
		errors,
		ok,
		fields: ok
			? {
					medicationId: values.medication,
					takenAt: timestampFromMs(when.at),
					amountMinor: amount ?? 0n,
					site: siteOf(site),
					note: values.note,
					unlinked: values.unlinked
				}
			: undefined
	};
}

/** A refused dose form: 400 with every value, and the key of one that adds. */
export const refusedDose = (values: DoseValues, errors: Record<string, string>, key?: string) =>
	fail(400, { values, errors, key });

/** The API's answer to a dose write: a medication that is gone reads as one to choose again. */
export function doseWriteFailed(err: unknown, values: DoseValues) {
	if (codeOf(err) === Code.NotFound) return refusedDose(values, { medication: 'Choose a medication' });
	throw toHttpError(err);
}
