import { Code } from '@connectrpc/connect';
import { fail, type RequestEvent } from '@sveltejs/kit';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Route } from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import { formatAmount, parseAmount, routeWord, UNITS } from '../dose.js';
import { MAX_HOURS, MAX_MEDICATION_NAME, MIN_HOURS } from '../glp.js';
import { codeOf, glp } from './glp.js';

/** One substance and route of the catalogue, its choices (each brand, then the generic name) and its strengths. */
export type CatalogGroup = {
	id: string;
	unit: string;
	choices: { value: string; label: string }[];
	strengths: { value: string; label: string }[];
};

export async function catalogGroups(event: RequestEvent): Promise<CatalogGroup[]> {
	try {
		const res = await glp(event).listCatalog({});
		return res.entries.map((e) => {
			const word = routeWord(e.route === Route.ORAL ? 'oral' : 'injection');
			const generic = e.genericName.charAt(0).toUpperCase() + e.genericName.slice(1);
			return {
				id: e.id,
				unit: e.unit,
				choices: [
					...e.brands.map((b) => ({ value: `${e.id}|${b}`, label: `${b} (${e.genericName}, ${word})` })),
					{ value: `${e.id}|`, label: `${generic}, no brand (${word})` }
				],
				strengths: e.strengthsMinor.map((s) => ({ value: String(s), label: formatAmount(s, e.unit) }))
			};
		});
	} catch (err) {
		throw toHttpError(err);
	}
}

/** The add form's values, as posted. */
export type MedicationValues = {
	medication: string;
	strength: string;
	strengthOther: string;
	name: string;
	route: string;
	unit: string;
	halfLife: string;
	timeToPeak: string;
};

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v : '';
};

const hours = (v: string) => {
	const n = Number(v.trim().replace(',', '.'));
	return v.trim() !== '' && Number.isFinite(n) && n >= MIN_HOURS && n <= MAX_HOURS ? n : null;
};

/** A custom medication's name and two values, checked; shared by the add and edit forms. */
export function readCustom(values: Pick<MedicationValues, 'name' | 'halfLife' | 'timeToPeak'>) {
	const errors: Record<string, string> = {};
	const name = values.name.trim();
	if (name === '') errors.name = 'Enter a name';
	else if ([...name].length > MAX_MEDICATION_NAME) errors.name = `At most ${MAX_MEDICATION_NAME} characters`;
	const hl = values.halfLife.trim() === '' ? undefined : hours(values.halfLife);
	const tp = values.timeToPeak.trim() === '' ? undefined : hours(values.timeToPeak);
	const range = `Enter hours from ${MIN_HOURS} to ${MAX_HOURS}`;
	if (hl === null) errors.halfLife = range;
	if (tp === null) errors.timeToPeak = range;
	if (hl !== null && tp !== null && (hl === undefined) !== (tp === undefined))
		errors[hl === undefined ? 'halfLife' : 'timeToPeak'] = 'Enter both values or neither';
	else if (hl && tp && tp >= hl / Math.LN2)
		errors.timeToPeak = 'This time to peak is too long for this half-life to draw a curve.';
	return {
		errors,
		name,
		halfLifeHours: hl ?? undefined,
		timeToPeakHours: tp ?? undefined
	};
}

/** Reads and checks the add form against the catalogue. */
export function readNewMedication(form: FormData, groups: CatalogGroup[]) {
	const values: MedicationValues = {
		medication: text(form, 'medication'),
		strength: '',
		strengthOther: '',
		name: text(form, 'name'),
		route: text(form, 'route'),
		unit: text(form, 'unit'),
		halfLife: text(form, 'half_life'),
		timeToPeak: text(form, 'time_to_peak')
	};
	const errors: Record<string, string> = {};
	if (values.medication === 'custom') {
		const c = readCustom(values);
		Object.assign(errors, c.errors);
		if (values.route !== 'injection' && values.route !== 'oral') errors.route = 'Choose how it is taken';
		if (!(UNITS as readonly string[]).includes(values.unit)) errors.unit = 'Choose a unit';
		const ok = Object.keys(errors).length === 0;
		return {
			values,
			errors,
			ok,
			request: ok
				? {
						source: {
							case: 'custom' as const,
							value: {
								name: c.name,
								route: values.route === 'oral' ? Route.ORAL : Route.INJECTION,
								unit: values.unit,
								halfLifeHours: c.halfLifeHours,
								timeToPeakHours: c.timeToPeakHours
							}
						}
					}
				: undefined
		};
	}
	const [id, brand = ''] = values.medication.split('|');
	const group = groups.find((g) => g.id === id);
	if (!group || !group.choices.some((c) => c.value === values.medication)) {
		return { values, errors: { medication: 'Choose a medication' }, ok: false, request: undefined };
	}
	values.strength = text(form, `strength_${id}`);
	values.strengthOther = text(form, `strength_other_${id}`);
	let strength = 0n;
	if (values.strength === 'other') {
		const typed = parseAmount(values.strengthOther, group.unit);
		if (typed === null) errors.strength = 'Enter an amount, like 0.25';
		else strength = typed;
	} else if (values.strength !== '') {
		if (!group.strengths.some((s) => s.value === values.strength)) errors.strength = 'Choose a strength';
		else strength = BigInt(values.strength);
	}
	const ok = Object.keys(errors).length === 0;
	return {
		values,
		errors,
		ok,
		request: ok
			? { source: { case: 'catalogId' as const, value: id }, brand, strengthMinor: strength }
			: undefined
	};
}

/** The refusal of a medication write the API made: eight active, or a value it would not take. */
export function medicationWriteFailed(err: unknown, values: object) {
	if (codeOf(err) === Code.FailedPrecondition)
		return fail(409, { values, errors: { form: 'Archive one to add another' } });
	if (codeOf(err) === Code.InvalidArgument)
		return fail(400, { values, errors: { form: 'Check the fields with a message.' } });
	throw toHttpError(err);
}
