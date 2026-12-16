import { toHttpError } from '@hom3lab/tenant-kit-server';
import { error, redirect, type RequestEvent } from '@sveltejs/kit';
import { INTAKE_KINDS, waterUnitName } from '../../../../lib/intake.js';
import { glp, profileOf, profileOrRedirect } from '../../../../lib/server/glp.js';
import { kindOf, newIntakeValues, readIntakeForm, refusedIntake } from '../../../../lib/server/intakes.js';
import type { Actions, PageServerLoad } from './$types';

/** The kind the URL names; an unknown or missing one is the kit's 404. */
function kindOfUrl(event: RequestEvent) {
	const kind = kindOf(event.url.searchParams.get('kind'));
	if (!kind) error(404, 'Not Found');
	return kind;
}

// Add protein, calories or water (the intake page spec's form): now by default, water in the person's unit.
export const load: PageServerLoad = async (event) => {
	const kind = kindOfUrl(event);
	const profile = await profileOrRedirect(event);
	return {
		kind,
		label: INTAKE_KINDS.find((k) => k.value === kind)?.label ?? '',
		unit: waterUnitName(profile.waterUnit),
		values: newIntakeValues(profile.timeZone)
	};
};

export const actions: Actions = {
	default: async (event) => {
		const kind = kindOfUrl(event);
		const profile = await profileOf(event);
		const form = readIntakeForm(await event.request.formData(), kind, waterUnitName(profile.waterUnit), profile.timeZone);
		if (!form.ok || !form.fields) return refusedIntake(form.values, form.errors);
		try {
			await glp(event).logIntake({ intake: form.fields });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/intake');
	}
};
