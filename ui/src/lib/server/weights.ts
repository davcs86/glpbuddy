import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { fail } from '@sveltejs/kit';
import {
	BandPosition,
	EntrySource,
	HeightUnit,
	WeightUnit,
	type BandStatus,
	type Length,
	type Mass,
	type Weight
} from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import {
	MAX_HEIGHT_CENTI_INCHES,
	MAX_HEIGHT_MM,
	MAX_NOTE,
	MAX_WEIGHT_CENTI_POUNDS,
	MAX_WEIGHT_GRAMS,
	MIN_HEIGHT_CENTI_INCHES,
	MIN_HEIGHT_MM,
	MIN_WEIGHT_CENTI_POUNDS,
	MIN_WEIGHT_GRAMS
} from '../glp.js';
import { dayHeading, when } from '@hom3lab/tenant-kit-ui';
import type { When } from '../dates.js';
import {
	formatBand,
	formatMass,
	lengthFields,
	massFields,
	weightUnitName,
	type Kept,
	type HeightUnitName,
	type LengthView,
	type MassView,
	type PairFields,
	type WeightUnitName
} from '../weight.js';
import { localFields, msOf, readWhen, whenNow, whenOf } from './records.js';

export const massView = (m: Mass | undefined): MassView | undefined =>
	m ? { grams: Number(m.grams), centiPounds: Number(m.centiPounds) } : undefined;

export const lengthView = (l: Length | undefined): LengthView | undefined =>
	l ? { millimetres: Number(l.millimetres), centiInches: Number(l.centiInches) } : undefined;


/** Where the latest weight stands against the band, as the weight page says it; null without a weight. */
export function standing(
	b: BandStatus,
	unit: WeightUnitName
): { position: 'inside' | 'above' | 'below'; text: string } | null {
	const low = massView(b.low);
	const high = massView(b.high);
	const distance = massView(b.distance);
	if (!low || !high) return null;
	if (b.position === BandPosition.INSIDE)
		return { position: 'inside', text: `Inside the band ${formatBand(low, high, unit)}` };
	if (!distance) return null;
	// Outside is never "by 0": grams round up to the hundredth of a kg shown; centi-pounds are shown exactly.
	const by = formatMass({ grams: Math.ceil(distance.grams / 10) * 10, centiPounds: distance.centiPounds }, unit);
	if (b.position === BandPosition.ABOVE) return { position: 'above', text: `Above the band by ${by}` };
	if (b.position === BandPosition.BELOW) return { position: 'below', text: `Below the band by ${by}` };
	return null;
}

/** "5 kg to your goal of 75 kg"; once it is passed "0.4 kg below your goal of 82 kg", or above for a goal of gaining. */
export function goalWords(distance: MassView, past: BandPosition, goal: string, unit: WeightUnitName): string {
	const side = past === BandPosition.ABOVE ? 'above' : past === BandPosition.BELOW ? 'below' : 'to';
	// Past the goal is never "0 kg": what the tenth would drop is shown to the hundredth.
	return `${formatMass(distance, unit, side !== 'to' && distance.grams < 50)} ${side} your goal of ${goal}`;
}

/** A stored weight as typed, with the text a form in unit draws for it; null without one. */
export function keptMass(m: Mass | undefined, typed: WeightUnit, unit: WeightUnitName): Kept | null {
	const v = massView(m);
	if (!v) return null;
	const lb = typed === WeightUnit.LB;
	return { unit: lb ? 'lb' : 'kg', value: String(lb ? v.centiPounds : v.grams), ...massFields(v, unit) };
}

/** A stored height as typed, with the text a form in unit draws for it; null without one. */
export function keptLength(l: Length | undefined, typed: HeightUnit, unit: HeightUnitName): Kept | null {
	const v = lengthView(l);
	if (!v) return null;
	const inches = typed === HeightUnit.FT_IN;
	return { unit: inches ? 'in' : 'cm', value: String(inches ? v.centiInches : v.millimetres), ...lengthFields(v, unit) };
}

/** The kept value a form posted for name, or null. */
export function readKept(form: FormData, name: string): Kept | null {
	const kept = {
		unit: text(form, `${name}_kept_unit`),
		value: text(form, `${name}_kept_value`),
		main: text(form, `${name}_kept_main`),
		minor: text(form, `${name}_kept_minor`)
	};
	return /^\d{1,9}$/.test(kept.value) && ['kg', 'lb', 'cm', 'in', 'ml', 'floz'].includes(kept.unit) ? kept : null;
}

/** Whether fields still hold the text drawn for kept. */
export const untouched = (fields: PairFields, kept: Kept | null | undefined): kept is Kept =>
	!!kept && fields.main === kept.main && fields.minor === kept.minor;

/** A weight as lists show it, in unit. */
export function weightView(w: Weight, unit: WeightUnitName, zone: string) {
	const ms = msOf(w.measuredAt) ?? 0;
	const local = localFields(ms, zone);
	return {
		id: w.id,
		value: formatMass(massView(w.weight) ?? { grams: 0, centiPounds: 0 }, unit),
		time: local.time,
		day: local.date,
		dayLabel: dayHeading(ms, Date.now(), zone),
		when: when(ms, Date.now(), zone),
		mcp: w.source === EntrySource.MCP
	};
}

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v.trim() : '';
};

/** Hundredths of the number typed (a comma is a decimal point), up to places decimals; null for anything else. */
export function hundredths(v: string, places: number): number | null {
	const m = v.replace(',', '.').match(/^(\d{1,4})(?:\.(\d+))?$/);
	if (!m || (m[2] !== undefined && m[2].length > places)) return null;
	return Number(m[1]) * 100 + Number((m[2] ?? '').padEnd(2, '0'));
}

/** A typed weight, as the contract's MassInput, or the rule's message. */
export type MassRead =
	| { ok: true; input: { value: { case: 'grams' | 'centiPounds'; value: bigint } } }
	| { ok: false; error: string };

const WEIGHT_RULE: Record<WeightUnitName, string> = {
	kg: 'from 20 to 500 kg',
	lb: 'from 44.1 to 1102.3 lb',
	st_lb: 'from 3 st 2.1 lb to 78 st 10.3 lb'
};

/** Reads a weight typed in unit from field (field_st and field_lb for st and lb); what names the field in messages. */
export function readMass(fields: PairFields, unit: WeightUnitName, what: string, kept?: Kept | null): MassRead {
	if (untouched(fields, kept) && (kept.unit === 'kg' || kept.unit === 'lb'))
		return { ok: true, input: { value: { case: kept.unit === 'lb' ? 'centiPounds' : 'grams', value: BigInt(kept.value) } } };
	const error = `Enter ${what} ${WEIGHT_RULE[unit]}`;
	if (unit === 'kg') {
		const c = hundredths(fields.main, 2);
		const g = c === null ? null : c * 10;
		if (g === null || g < MIN_WEIGHT_GRAMS || g > MAX_WEIGHT_GRAMS) return { ok: false, error };
		return { ok: true, input: { value: { case: 'grams', value: BigInt(g) } } };
	}
	let c: number | null;
	if (unit === 'lb') c = hundredths(fields.main, 2);
	else {
		const st = /^\d{1,3}$/.test(fields.main) ? Number(fields.main) : null;
		const lb = fields.minor === '' ? 0 : hundredths(fields.minor, 2);
		c = st === null || lb === null || lb >= 1400 ? null : st * 1400 + lb;
	}
	if (c === null || c < MIN_WEIGHT_CENTI_POUNDS || c > MAX_WEIGHT_CENTI_POUNDS) return { ok: false, error };
	return { ok: true, input: { value: { case: 'centiPounds', value: BigInt(c) } } };
}

/** A typed height, as the contract's LengthInput, or the rule's message. */
export type LengthRead =
	| { ok: true; input: { value: { case: 'millimetres' | 'centiInches'; value: bigint } } }
	| { ok: false; error: string };

export function readLength(fields: PairFields, unit: HeightUnitName, kept?: Kept | null): LengthRead {
	if (untouched(fields, kept) && (kept.unit === 'cm' || kept.unit === 'in'))
		return {
			ok: true,
			input: { value: { case: kept.unit === 'in' ? 'centiInches' : 'millimetres', value: BigInt(kept.value) } }
		};
	if (unit === 'cm') {
		const c = hundredths(fields.main, 1);
		const mm = c === null ? null : c / 10;
		if (mm === null || mm < MIN_HEIGHT_MM || mm > MAX_HEIGHT_MM)
			return { ok: false, error: 'Enter a height from 50 to 272 cm' };
		return { ok: true, input: { value: { case: 'millimetres', value: BigInt(mm) } } };
	}
	const ft = /^\d$/.test(fields.main) ? Number(fields.main) : null;
	const inches = fields.minor === '' ? 0 : hundredths(fields.minor, 2);
	const ci = ft === null || inches === null || inches >= 1200 ? null : ft * 1200 + inches;
	if (ci === null || ci < MIN_HEIGHT_CENTI_INCHES || ci > MAX_HEIGHT_CENTI_INCHES)
		return { ok: false, error: 'Enter a height from 1 ft 8 in to 8 ft 11 in' };
	return { ok: true, input: { value: { case: 'centiInches', value: BigInt(ci) } } };
}

/** The pair of fields named name (name, or name_st and name_lb, or name_ft and name_in) in the unit drawn. */
export function pairOf(form: FormData, name: string, unit: WeightUnitName | HeightUnitName): PairFields {
	if (unit === 'st_lb') return { main: text(form, `${name}_st`), minor: text(form, `${name}_lb`) };
	if (unit === 'ft_in') return { main: text(form, `${name}_ft`), minor: text(form, `${name}_in`) };
	return { main: text(form, name), minor: '' };
}

/** A weight form's fields, and the unit they are in: a form that comes back is drawn in it again. */
export type WeightValues = PairFields & { unit: WeightUnitName; when: When; note: string; kept: Kept | null };

/** A new weight's fields: empty, now. */
export function newWeightValues(unit: WeightUnitName, zone: string): WeightValues {
	return { main: '', minor: '', unit, when: whenNow(zone), note: '', kept: null };
}

/** A stored weight's fields, in unit, with the value as it was typed. */
export function weightValues(w: Weight | undefined, unit: WeightUnitName, zone: string): WeightValues {
	return {
		...massFields(massView(w?.weight), unit),
		unit,
		when: whenOf(msOf(w?.measuredAt) ?? 0, zone),
		note: w?.note ?? '',
		kept: keptMass(w?.weight, w?.typedUnit ?? WeightUnit.KG, unit)
	};
}

/** Reads and checks the weight form, in the unit its fields were drawn in; a refusal carries every value. */
export function readWeightForm(form: FormData, profileUnit: WeightUnitName, zone: string) {
	const unit = weightUnitName(text(form, 'weight_shown') || profileUnit);
	const pair = pairOf(form, 'weight', unit);
	const raw = form.get('note');
	const when = readWhen(form, zone);
	const values: WeightValues = {
		...pair,
		unit,
		when: when.when,
		note: typeof raw === 'string' ? raw : '',
		kept: readKept(form, 'weight')
	};
	const errors: Record<string, string> = {};
	const mass = readMass(pair, unit, 'a weight', values.kept);
	if (!mass.ok) errors.weight = mass.error;
	if (when.error) errors.when = when.error;
	if ([...values.note].length > MAX_NOTE) errors.note = `At most ${MAX_NOTE} characters`;
	const ok = Object.keys(errors).length === 0;
	return {
		values,
		errors,
		ok,
		fields:
			ok && mass.ok ? { measuredAt: timestampFromMs(when.at), weight: mass.input, note: values.note } : undefined
	};
}

/** A refused weight form: 400 with every value, and the key of one that adds. */
export const refusedWeight = (values: WeightValues, errors: Record<string, string>, key?: string) =>
	fail(400, { values, errors, key });
