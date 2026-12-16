import { toHttpError } from '@hom3lab/tenant-kit-server';
import { error, redirect, type RequestEvent } from '@sveltejs/kit';
import { INTAKE_KINDS, waterUnitName } from '../../../../lib/intake.js';
import { glp, profileOf, profileOrRedirect } from '../../../../lib/server/glp.js';
import { intakeValues, kindOfIntake, readIntakeForm, refusedIntake } from '../../../../lib/server/intakes.js';
import type { Actions, PageServerLoad } from './$types';

async function intake(event: RequestEvent<{ entry: string }>) {
	let found;
	try {
		found = (await glp(event).getIntake({ id: event.params.entry })).intake;
	} catch (err) {
		throw toHttpError(err);
	}
	if (!found) error(404, 'Not Found');
	return found;
}

// Edit protein, calories or water, the kind fixed by the entry: another person's entry, or none, is the kit's 404.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	const unit = waterUnitName(profile.waterUnit);
	const i = await intake(event);
	const kind = kindOfIntake(i);
	return {
		id: event.params.entry,
		kind,
		label: INTAKE_KINDS.find((k) => k.value === kind)?.label ?? '',
		unit,
		values: intakeValues(i, unit, profile.timeZone)
	};
};

export const actions: Actions = {
	save: async (event) => {
		const profile = await profileOf(event);
		const i = await intake(event);
			const form = readIntakeForm(
			await event.request.formData(),
			kindOfIntake(i),
			waterUnitName(profile.waterUnit),
			profile.timeZone
		);
		if (!form.ok || !form.fields) return refusedIntake(form.values, form.errors);
		try {
			await glp(event).updateIntake({ id: event.params.entry, intake: form.fields });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/intake');
	},
	delete: async (event) => {
		try {
			await glp(event).deleteIntake({ id: event.params.entry });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/intake');
	}
};
