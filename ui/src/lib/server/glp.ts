import type { MessageInitShape } from '@bufbuild/protobuf';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code, ConnectError } from '@connectrpc/connect';
import { fail, redirect, type RequestEvent } from '@sveltejs/kit';
import {
	GlpbuddyService,
	HeightUnit,
	WaterUnit,
	WeightUnit,
	type Mass,
	type Profile,
	type ProfileSettings,
	type ProfileSettingsSchema
} from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import { dayLabel } from '@hom3lab/tenant-kit-ui';
import { MAX_DISPLAY_NAME } from '../glp.js';
import { waterUnitName } from '../intake.js';
import {
	formatBand,
	heightUnitName,
	lengthFields,
	massFields,
	weightUnitName,
	type Kept,
	type MassView,
	type PairFields
} from '../weight.js';
import { server } from './api.js';
import { readTargets, targetValues, type TargetValues } from './intakes.js';
import { keptLength, keptMass, lengthView, massView, pairOf, readKept, readLength, readMass } from './weights.js';

/** glpbuddy's API as the signed-in person. */
export const glp = (event: RequestEvent) => server().api.forRequest(event).service(GlpbuddyService);

/** The Connect code of a failed call, or undefined for anything else. */
export const codeOf = (err: unknown): Code | undefined =>
	err instanceof ConnectError ? err.code : undefined;

/** Pages that show a record are never cached. */
export const noStore = (event: RequestEvent) => event.setHeaders({ 'cache-control': 'no-store' });

/** The profile form's own fields: everything a profile page shows except maintenance mode, which its sheets write. */
export type ProfileFormValues = {
	displayName: string;
	timeZone: string;
	weightUnit: string;
	heightUnit: string;
	waterUnit: string;
	/** Height and goal weight as the Body fields show them, in the units named by heightShown and goalShown. */
	height: PairFields;
	goal: PairFields;
	heightShown: string;
	goalShown: string;
	/** The stored height and goal as typed, re-sent while their fields are not edited. */
	heightKept: Kept | null;
	goalKept: Kept | null;
	/** The daily targets as the Daily targets fields show them. */
	targets: TargetValues;
};

/** The plain profile a page shows. */
export type ProfileView = ProfileFormValues & {
	/** Maintenance mode as the Maintenance group says it; null while off. */
	maintenance: { sinceDate: string; since: string; band: string; low: MassView; high: MassView } | null;
};

const weight: Record<string, WeightUnit> = { kg: WeightUnit.KG, lb: WeightUnit.LB, st_lb: WeightUnit.ST_LB };
const height: Record<string, HeightUnit> = { cm: HeightUnit.CM, ft_in: HeightUnit.FT_IN };
const water: Record<string, WaterUnit> = { ml: WaterUnit.ML, floz: WaterUnit.FLOZ };
const nameOf = <T>(m: Record<string, T>, v: T) => Object.keys(m).find((k) => m[k] === v) ?? '';

/** The maintenance mode a profile stores, as a page says it. */
function maintenanceView(p: Profile | undefined, unit: string): ProfileView['maintenance'] {
	const m = p?.maintenance;
	const low = massView(m?.low);
	const high = massView(m?.high);
	if (!m || !low || !high) return null;
	const shown = weightUnitName(unit);
	return {
		sinceDate: m.sinceDate,
		since: dayLabel(m.sinceDate, Date.now(), p?.timeZone || 'UTC'),
		band: formatBand(low, high, shown),
		low,
		high
	};
}

export function profileView(p: Profile | undefined): ProfileView {
	const weightUnit = nameOf(weight, p?.weightUnit);
	const heightUnit = nameOf(height, p?.heightUnit);
	return {
		displayName: p?.displayName ?? '',
		timeZone: p?.timeZone ?? '',
		weightUnit,
		heightUnit,
		waterUnit: nameOf(water, p?.waterUnit),
		height: lengthFields(lengthView(p?.height), heightUnitName(heightUnit)),
		goal: massFields(massView(p?.goalWeight), weightUnitName(weightUnit)),
		heightShown: heightUnitName(heightUnit),
		goalShown: weightUnitName(weightUnit),
		heightKept: keptLength(p?.height, p?.heightTypedUnit ?? HeightUnit.CM, heightUnitName(heightUnit)),
		goalKept: keptMass(p?.goalWeight, p?.goalTypedUnit ?? WeightUnit.KG, weightUnitName(weightUnit)),
		targets: targetValues(p?.targets, waterUnitName(nameOf(water, p?.waterUnit))),
		maintenance: maintenanceView(p, weightUnit)
	};
}

/** The plain-object form of the settings, so that a spread of it keeps its shape. */
export type ProfileSettingsInit = Exclude<MessageInitShape<typeof ProfileSettingsSchema>, ProfileSettings>;

/** Every setting of p as it was typed, to be sent again unchanged: the column of each typed unit, the band, the dismissal. */
export function settingsOf(p: Profile): ProfileSettingsInit {
	const kg = (m: Mass | undefined, typed: WeightUnit) =>
		m && { value: typed === WeightUnit.LB ? { case: 'centiPounds' as const, value: m.centiPounds } : { case: 'grams' as const, value: m.grams } };
	const t = p.targets;
	return {
		displayName: p.displayName,
		timeZone: p.timeZone,
		weightUnit: p.weightUnit,
		heightUnit: p.heightUnit,
		waterUnit: p.waterUnit,
		height: p.height && {
			value:
				p.heightTypedUnit === HeightUnit.FT_IN
					? { case: 'centiInches' as const, value: p.height.centiInches }
					: { case: 'millimetres' as const, value: p.height.millimetres }
		},
		goalWeight: kg(p.goalWeight, p.goalTypedUnit),
		targets: {
			proteinGrams: t?.proteinGrams ?? 0n,
			caloriesKcal: t?.caloriesKcal ?? 0n,
			water: t?.water && {
				value:
					t.waterTypedUnit === WaterUnit.FLOZ
						? { case: 'centiFluidOunces' as const, value: t.water.centiFluidOunces }
						: { case: 'millilitres' as const, value: t.water.millilitres }
			}
		},
		maintenance: p.maintenance && {
			centre: kg(p.maintenance.centre, p.maintenance.centreTypedUnit),
			halfWidth: {
				value:
					p.maintenance.halfWidthTypedUnit === WeightUnit.LB
						? { case: 'centiPounds' as const, value: p.maintenance.halfWidth?.centiPounds ?? 0n }
						: { case: 'grams' as const, value: p.maintenance.halfWidth?.grams ?? 0n }
			}
		},
		maintenanceOfferDismissed: p.maintenanceOfferDismissed
	};
}

/**
 * The signed-in person's profile; a person without one, or an account with no record of its own, goes to Home, which
 * welcomes the first and shows the second its one card.
 */
export async function profileOrRedirect(event: RequestEvent): Promise<ProfileView> {
	noStore(event);
	return profileOf(event);
}

/** profileOrRedirect for a form action: the page's load, which runs after it without JavaScript, sets no-store. */
export async function profileOf(event: RequestEvent): Promise<ProfileView> {
	return profileView(await freshProfile(event));
}

/** The profile as the API holds it, read now; a person without one goes to Home. */
export async function freshProfile(event: RequestEvent): Promise<Profile> {
	let profile: Profile | undefined;
	try {
		profile = (await glp(event).getProfile({})).profile;
	} catch (err) {
		if (codeOf(err) === Code.NotFound || codeOf(err) === Code.PermissionDenied) redirect(303, '/');
		throw toHttpError(err);
	}
	if (!profile) redirect(303, '/');
	return profile;
}

/** Whether a form was posted by its script, which stays on the page and toasts; without one the page itself answers. */
export const scripted = (event: RequestEvent): boolean => event.request.headers.has('x-sveltekit-action');

/** Every IANA time zone this server knows, for the time zone list. */
export const zones = (): string[] => Intl.supportedValuesOf('timeZone');

/** The profile form's fields, read and checked; failure carries every value and a message per field. */
export function readProfileForm(form: FormData) {
	const heightShown = heightUnitName(String(form.get('height_shown') ?? ''));
	const goalShown = weightUnitName(String(form.get('goal_shown') ?? ''));
	const targets = readTargets(form);
	const values: ProfileFormValues = {
		displayName: String(form.get('display_name') ?? '').trim(),
		timeZone: String(form.get('time_zone') ?? ''),
		weightUnit: String(form.get('weight_unit') ?? ''),
		heightUnit: String(form.get('height_unit') ?? ''),
		waterUnit: String(form.get('water_unit') ?? ''),
		height: pairOf(form, 'height', heightShown),
		goal: pairOf(form, 'goal', goalShown),
		heightShown,
		goalShown,
		heightKept: readKept(form, 'height'),
		goalKept: readKept(form, 'goal'),
		targets: targets.values
	};
	const errors: Record<string, string> = {};
	if (values.displayName === '') errors.displayName = 'Enter your name';
	else if ([...values.displayName].length > MAX_DISPLAY_NAME)
		errors.displayName = `At most ${MAX_DISPLAY_NAME} characters`;
	if (!zones().includes(values.timeZone)) errors.timeZone = 'Choose your time zone from the list';
	if (!(values.weightUnit in weight)) errors.weightUnit = 'Choose a unit';
	if (!(values.heightUnit in height)) errors.heightUnit = 'Choose a unit';
	if (!(values.waterUnit in water)) errors.waterUnit = 'Choose a unit';
	// The Body fields, on the profile page only: empty is none; each is read in the unit it was drawn in.
	const blank = (f: PairFields) => f.main === '' && f.minor === '';
	const heightRead = blank(values.height) ? undefined : readLength(values.height, heightShown, values.heightKept);
	const goalRead = blank(values.goal) ? undefined : readMass(values.goal, goalShown, 'a goal', values.goalKept);
	if (heightRead && !heightRead.ok) errors.height = heightRead.error;
	if (goalRead && !goalRead.ok) errors.goal = goalRead.error;
	Object.assign(errors, targets.errors);
	const settings = {
		height: heightRead?.ok ? heightRead.input : undefined,
		goalWeight: goalRead?.ok ? goalRead.input : undefined,
		displayName: values.displayName,
		timeZone: values.timeZone,
		weightUnit: weight[values.weightUnit],
		heightUnit: height[values.heightUnit],
		waterUnit: water[values.waterUnit],
		targets: targets.input
	};
	return { values, errors, settings, ok: Object.keys(errors).length === 0 };
}

/** The answer to a refused profile form: 400 with every value. */
export const refused = (values: ProfileFormValues, errors: Record<string, string>) => fail(400, { values, errors });
