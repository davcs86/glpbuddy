import type { MessageInitShape } from '@bufbuild/protobuf';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { fail } from '@sveltejs/kit';
import {
	EntrySource,
	WaterUnit,
	type DailyIntake,
	type Intake,
	type IntakeFieldsSchema,
	type IntakeTargets,
	type IntakeTargetsInputSchema,
	type Volume,
	type VolumeInputSchema
} from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import {
	MAX_CALORIES_KCAL,
	MAX_NOTE,
	MAX_PROTEIN_GRAMS,
	MAX_WATER_CENTI_FLOZ,
	MAX_WATER_ML,
	MIN_WATER_CENTI_FLOZ,
	MIN_WATER_ML
} from '../glp.js';
import { formatShortDay } from '../dates.js';
import {
	againstTarget,
	centiText,
	INTAKE_KINDS,
	unitWord,
	waterNumber,
	waterUnitName,
	type IntakeKind,
	type VolumeView,
	type WaterUnitName
} from '../intake.js';
import type { Kept } from '../weight.js';
import { FUTURE_TOLERANCE_MS } from './constants.js';
import { formatDay, formatWhen, localFields, msOf, zonedToMs } from './records.js';
import { hundredths, readKept } from './weights.js';

export const volumeView = (v: Volume | undefined): VolumeView | undefined =>
	v ? { millilitres: Number(v.millilitres), centiFluidOunces: Number(v.centiFluidOunces) } : undefined;

/** A kind named in a URL, or null. */
export const kindOf = (value: string | null): IntakeKind | null =>
	INTAKE_KINDS.find((k) => k.value === value)?.value ?? null;

const labelOf = (kind: IntakeKind) => INTAKE_KINDS.find((k) => k.value === kind)?.label ?? 'Protein';

/** An intake's kind: the case of its amount. */
export function kindOfIntake(i: Intake): IntakeKind {
	if (i.amount.case === 'caloriesKcal') return 'calories';
	return i.amount.case === 'water' ? 'water' : 'protein';
}

/** A water amount as typed, with the text a form in unit draws for it; null without one. */
export function keptVolume(v: Volume | undefined, typed: WaterUnit, unit: WaterUnitName): Kept | null {
	const view = volumeView(v);
	if (!view) return null;
	const floz = typed === WaterUnit.FLOZ;
	return { unit: floz ? 'floz' : 'ml', value: String(floz ? view.centiFluidOunces : view.millilitres), main: waterNumber(view, unit), minor: '' };
}

/** The date days from date ("2026-12-15"). */
export const addDays = (date: string, days: number) => {
	const [y, m, d] = date.split('-').map(Number);
	return new Date(Date.UTC(y, m - 1, d + days)).toISOString().slice(0, 10);
};

/** An intake as lists show it, with water in unit. */
export function intakeView(i: Intake, water: WaterUnitName, zone: string) {
	const kind = kindOfIntake(i);
	const view = i.amount.case === 'water' ? volumeView(i.amount.value) : undefined;
	const amount =
		i.amount.case === 'water' ? waterNumber(view ?? { millilitres: 0, centiFluidOunces: 0 }, water) : String(i.amount.value ?? 0n);
	const ms = msOf(i.at) ?? 0;
	const local = localFields(ms, zone);
	const label = labelOf(kind);
	return {
		id: i.id,
		kind,
		label,
		amount,
		value: `${amount} ${unitWord(kind, water)}`,
		text: `${label} ${amount} ${unitWord(kind, water)}`,
		time: local.time,
		day: local.date,
		dayLabel: formatDay(ms, zone),
		when: formatWhen(ms, zone),
		mcp: i.source === EntrySource.MCP
	};
}

/** A target's number, or null when there is none. */
const targetOf = (n: bigint | undefined) => (n !== undefined && n > 0n ? String(n) : null);

/** The water target's number in unit, or null when there is none. */
const waterTargetOf = (t: IntakeTargets | undefined, unit: WaterUnitName) => {
	const v = volumeView(t?.water);
	return v && v.millilitres > 0 ? waterNumber(v, unit) : null;
};

/** The last days as a table: each heading carries its unit and target ("Water, of 2200 ml"), the cells the numbers. */
export function daysTable(days: DailyIntake[], t: IntakeTargets | undefined, water: WaterUnitName, zone: string) {
	const head = (kind: IntakeKind, target: string | null) =>
		`${labelOf(kind)}, ${target === null ? '' : `of ${target} `}${unitWord(kind, water)}`;
	return {
		heads: [
			head('protein', targetOf(t?.proteinGrams)),
			head('calories', targetOf(t?.caloriesKcal)),
			head('water', waterTargetOf(t, water))
		],
		rows: days.map((d) => ({
			date: d.date,
			label: formatShortDay(d.date, zone),
			cells: [
				String(d.proteinGrams),
				String(d.caloriesKcal),
				waterNumber(volumeView(d.water) ?? { millilitres: 0, centiFluidOunces: 0 }, water)
			]
		}))
	};
}

/** A day's totals each against its target ("30 of 120 g"), water in unit. */
export function dayTotalsView(d: DailyIntake, t: IntakeTargets | undefined, water: WaterUnitName) {
	const volume = volumeView(d.water) ?? { millilitres: 0, centiFluidOunces: 0 };
	return {
		date: d.date,
		protein: againstTarget(String(d.proteinGrams), targetOf(t?.proteinGrams), 'g'),
		calories: againstTarget(String(d.caloriesKcal), targetOf(t?.caloriesKcal), 'kcal'),
		water: againstTarget(waterNumber(volume, water), waterTargetOf(t, water), unitWord('water', water))
	};
}

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v.trim() : '';
};

type Read<T> = { ok: true; value: T } | { ok: false; error: string };

type VolumeInit = MessageInitShape<typeof VolumeInputSchema>;

function readNumber(typed: string, min: number, max: number, unit: string, what: string, whole = false): Read<bigint> {
	const range = `from ${min} to ${max} ${unit}`;
	if (whole && typed !== '' && !/^\d+$/.test(typed))
		return { ok: false, error: `Enter a whole number${what === 'a target' ? ' target' : ''} ${range}` };
	const n = /^\d{1,5}$/.test(typed) ? Number(typed) : null;
	if (n === null || n < min || n > max) return { ok: false, error: `Enter ${what} ${range}` };
	return { ok: true, value: BigInt(n) };
}

function readWater(typed: string, unit: WaterUnitName, what: string, kept: Kept | null): Read<VolumeInit> {
	if (kept && typed === kept.main && (kept.unit === 'ml' || kept.unit === 'floz'))
		return {
			ok: true,
			value: { value: { case: kept.unit === 'floz' ? 'centiFluidOunces' : 'millilitres', value: BigInt(kept.value) } }
		};
	if (unit === 'ml') {
		const r = readNumber(typed, MIN_WATER_ML, MAX_WATER_ML, 'ml', what);
		return r.ok ? { ok: true, value: { value: { case: 'millilitres', value: r.value } } } : r;
	}
	const c = hundredths(typed, 2);
	if (c === null || c < MIN_WATER_CENTI_FLOZ || c > MAX_WATER_CENTI_FLOZ)
		return {
			ok: false,
			error: `Enter ${what} from ${centiText(MIN_WATER_CENTI_FLOZ)} to ${centiText(MAX_WATER_CENTI_FLOZ)} US fl oz`
		};
	return { ok: true, value: { value: { case: 'centiFluidOunces', value: BigInt(c) } } };
}

type IntakeFieldsInit = MessageInitShape<typeof IntakeFieldsSchema>;

/** An entry's fields: the amount as text, the unit water is in (a form that comes back is drawn in it again), the time
 * and the note, and the amount's kept value (water). */
export type IntakeValues = { amount: string; unit: WaterUnitName; date: string; time: string; note: string; kept: Kept | null };

/** A new intake's fields: empty, now. */
export function newIntakeValues(unit: WaterUnitName, zone: string): IntakeValues {
	const now = localFields(Date.now(), zone);
	return { amount: '', unit, date: now.date, time: now.time, note: '', kept: null };
}

/** A stored intake's fields, water in unit and as it was typed. */
export function intakeValues(i: Intake, water: WaterUnitName, zone: string): IntakeValues {
	const at = localFields(msOf(i.at) ?? 0, zone);
	const volume = i.amount.case === 'water' ? i.amount.value : undefined;
	return {
		amount: intakeView(i, water, zone).amount,
		unit: water,
		date: at.date,
		time: at.time,
		note: i.note,
		kept: keptVolume(volume, i.waterTypedUnit, water)
	};
}

/** Reads and checks the intake form of kind, water in the unit its field was drawn in; a refusal carries every value. */
export function readIntakeForm(form: FormData, kind: IntakeKind, water: WaterUnitName, zone: string) {
	const unit = waterUnitName(text(form, 'amount_shown') || water);
	const raw = form.get('note');
	const values: IntakeValues = {
		amount: text(form, 'amount'),
		unit,
		date: text(form, 'date'),
		time: text(form, 'time'),
		note: typeof raw === 'string' ? raw : '',
		kept: kind === 'water' ? readKept(form, 'amount') : null
	};
	const errors: Record<string, string> = {};
	let amount: IntakeFieldsInit['amount'];
	if (kind === 'water') {
		const r = readWater(values.amount, unit, 'an amount', values.kept);
		if (r.ok) amount = { case: 'water', value: r.value };
		else errors.amount = r.error;
	} else {
		const r =
			kind === 'protein'
				? readNumber(values.amount, 1, MAX_PROTEIN_GRAMS, 'g', 'an amount', true)
				: readNumber(values.amount, 1, MAX_CALORIES_KCAL, 'kcal', 'an amount', true);
		if (r.ok) amount = { case: kind === 'protein' ? 'proteinGrams' : 'caloriesKcal', value: r.value };
		else errors.amount = r.error;
	}
	const at = zonedToMs(values.date, values.time, zone);
	if (at === null) errors.when = 'Enter a date and a time';
	else if (at > Date.now() + FUTURE_TOLERANCE_MS) errors.when = "The time can’t be in the future.";
	else if (at < Date.UTC(2000, 0, 1)) errors.when = "The date can’t be before 2000.";
	if ([...values.note].length > MAX_NOTE) errors.note = `At most ${MAX_NOTE} characters`;
	const ok = Object.keys(errors).length === 0;
	const fields: IntakeFieldsInit | undefined =
		ok && amount && at !== null ? { amount, at: timestampFromMs(at), note: values.note } : undefined;
	return { values, errors, ok, fields };
}

/** A refused intake form: 400 with every value, and the key of one that adds. */
export const refusedIntake = (values: IntakeValues, errors: Record<string, string>, key?: string) =>
	fail(400, { values, errors, key });

/** The daily targets as the profile form shows them: each number, and the water one in the unit it was drawn in. */
export type TargetValues = {
	protein: string;
	calories: string;
	water: string;
	waterShown: WaterUnitName;
	waterKept: Kept | null;
};

/** The targets as the profile form draws them, the water one in unit. */
export function targetValues(t: IntakeTargets | undefined, water: WaterUnitName): TargetValues {
	return {
		protein: targetOf(t?.proteinGrams) ?? '',
		calories: targetOf(t?.caloriesKcal) ?? '',
		water: waterTargetOf(t, water) ?? '',
		waterShown: water,
		waterKept: waterTargetOf(t, water) === null ? null : keptVolume(t?.water, t?.waterTypedUnit ?? WaterUnit.ML, water)
	};
}

/** Reads the targets of the profile form; a blank field is none, and the water one is read in the unit it was drawn in. */
export function readTargets(form: FormData) {
	const values: TargetValues = {
		protein: text(form, 'protein_target'),
		calories: text(form, 'calories_target'),
		water: text(form, 'water_target'),
		waterShown: waterUnitName(text(form, 'water_target_shown')),
		waterKept: readKept(form, 'water_target')
	};
	const errors: Record<string, string> = {};
	const input: MessageInitShape<typeof IntakeTargetsInputSchema> = { proteinGrams: 0n, caloriesKcal: 0n };
	if (values.protein !== '') {
		const r = readNumber(values.protein, 1, MAX_PROTEIN_GRAMS, 'g', 'a target', true);
		if (r.ok) input.proteinGrams = r.value;
		else errors.proteinTarget = r.error;
	}
	if (values.calories !== '') {
		const r = readNumber(values.calories, 1, MAX_CALORIES_KCAL, 'kcal', 'a target', true);
		if (r.ok) input.caloriesKcal = r.value;
		else errors.caloriesTarget = r.error;
	}
	if (values.water !== '') {
		const r = readWater(values.water, values.waterShown, 'a target', values.waterKept);
		if (r.ok) input.water = r.value;
		else errors.waterTarget = r.error;
	}
	return { values, errors, input };
}
