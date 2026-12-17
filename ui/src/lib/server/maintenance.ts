import type { MessageInitShape } from '@bufbuild/protobuf';
import {
	type BandWidthInputSchema,
	type Profile
} from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import {
	MAX_BAND_HALF_CENTI_POUNDS,
	MAX_BAND_HALF_GRAMS,
	MIN_BAND_HALF_CENTI_POUNDS,
	MIN_BAND_HALF_GRAMS
} from '../glp.js';
import { massFields, weightUnitName, type Kept, type PairFields, type WeightUnitName } from '../weight.js';
import { BAND_HALF_DEFAULT } from './constants.js';
import { hundredths, keptMass, massView, pairOf, readKept, readMass, untouched } from './weights.js';

/** The maintenance sheet's fields: the centre in the profile's unit, the half-width in kg or lb, each with its kept value. */
export type MaintenanceValues = {
	centre: PairFields;
	centreShown: WeightUnitName;
	centreKept: Kept | null;
	half: PairFields;
	halfShown: 'kg' | 'lb';
	halfKept: Kept | null;
};

/** The half-width's unit for a profile unit: pounds for lb and st_lb. */
const halfUnit = (unit: WeightUnitName): 'kg' | 'lb' => (unit === 'kg' ? 'kg' : 'lb');

/** The stored band as the sheet draws it in unit, else the goal as typed and the default half-width. */
export function maintenanceValues(p: Profile, unit: WeightUnitName): MaintenanceValues {
	const shown = halfUnit(unit);
	const m = p.maintenance;
	if (m) {
		const half = massView(m.halfWidth);
		return {
			centre: massFields(massView(m.centre), unit),
			centreShown: unit,
			centreKept: keptMass(m.centre, m.centreTypedUnit, unit),
			half: massFields(half, shown),
			halfShown: shown,
			halfKept: keptMass(m.halfWidth, m.halfWidthTypedUnit, shown)
		};
	}
	return {
		centre: massFields(massView(p.goalWeight), unit),
		centreShown: unit,
		centreKept: keptMass(p.goalWeight, p.goalTypedUnit, unit),
		half: { main: BAND_HALF_DEFAULT[shown], minor: '' },
		halfShown: shown,
		halfKept: null
	};
}

type BandWidthRead =
	| { ok: true; input: MessageInitShape<typeof BandWidthInputSchema> }
	| { ok: false; error: string };

/** A typed half-width in kg or lb, as the contract's BandWidthInput, or the rule's message. */
export function readBandWidth(fields: PairFields, unit: 'kg' | 'lb', kept: Kept | null): BandWidthRead {
	if (untouched(fields, kept) && (kept.unit === 'kg' || kept.unit === 'lb'))
		return { ok: true, input: { value: { case: kept.unit === 'lb' ? 'centiPounds' : 'grams', value: BigInt(kept.value) } } };
	const c = hundredths(fields.main, 2);
	if (unit === 'kg') {
		const g = c === null ? null : c * 10;
		if (g === null || g < MIN_BAND_HALF_GRAMS || g > MAX_BAND_HALF_GRAMS)
			return { ok: false, error: 'Enter a half-width from 0.1 to 20 kg' };
		return { ok: true, input: { value: { case: 'grams', value: BigInt(g) } } };
	}
	if (c === null || c < MIN_BAND_HALF_CENTI_POUNDS || c > MAX_BAND_HALF_CENTI_POUNDS)
		return { ok: false, error: 'Enter a half-width from 0.22 to 44.09 lb' };
	return { ok: true, input: { value: { case: 'centiPounds', value: BigInt(c) } } };
}

/** The maintenance sheet's form, read and checked; a refusal carries every value and a message per field. */
export function readMaintenanceForm(form: FormData) {
	const centreShown = weightUnitName(String(form.get('centre_shown') ?? ''));
	const halfShown = halfUnit(weightUnitName(String(form.get('half_shown') ?? '')));
	const values: MaintenanceValues = {
		centre: pairOf(form, 'centre', centreShown),
		centreShown,
		centreKept: readKept(form, 'centre'),
		half: pairOf(form, 'half', halfShown),
		halfShown,
		halfKept: readKept(form, 'half')
	};
	const errors: Record<string, string> = {};
	const centre = readMass(values.centre, centreShown, 'a centre', values.centreKept);
	const half = readBandWidth(values.half, halfShown, values.halfKept);
	if (!centre.ok) errors.centre = centre.error;
	if (!half.ok) errors.half = half.error;
	const input = centre.ok && half.ok ? { centre: centre.input, halfWidth: half.input } : undefined;
	return { values, errors, input, ok: input !== undefined };
}

