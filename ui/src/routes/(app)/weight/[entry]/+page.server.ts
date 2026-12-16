import { toHttpError } from '@hom3lab/tenant-kit-server';
import { redirect, type RequestEvent } from '@sveltejs/kit';
import { weightUnitName } from '../../../../lib/weight.js';
import { glp, profileOf, profileOrRedirect } from '../../../../lib/server/glp.js';
import { readWeightForm, refusedWeight, weightValues } from '../../../../lib/server/weights.js';
import type { Actions, PageServerLoad } from './$types';

async function weight(event: RequestEvent<{ entry: string }>) {
	try {
		return (await glp(event).getWeight({ id: event.params.entry })).weight;
	} catch (err) {
		throw toHttpError(err);
	}
}

// Edit weight: another person's weight, or none, is the kit's 404.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	const unit = weightUnitName(profile.weightUnit);
	const w = await weight(event);
	return { id: event.params.entry, unit, values: weightValues(w, unit, profile.timeZone) };
};

export const actions: Actions = {
	save: async (event) => {
		const profile = await profileOf(event);
		const form = readWeightForm(await event.request.formData(), weightUnitName(profile.weightUnit), profile.timeZone);
		if (!form.ok || !form.fields) return refusedWeight(form.values, form.errors);
		try {
			await glp(event).updateWeight({ id: event.params.entry, weight: form.fields });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/weight');
	},
	delete: async (event) => {
		try {
			await glp(event).deleteWeight({ id: event.params.entry });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/weight');
	}
};
