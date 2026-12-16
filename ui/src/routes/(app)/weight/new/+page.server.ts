import { toHttpError } from '@hom3lab/tenant-kit-server';
import { redirect } from '@sveltejs/kit';
import { weightUnitName } from '../../../../lib/weight.js';
import { glp, profileOf, profileOrRedirect } from '../../../../lib/server/glp.js';
import { newWeightValues, readWeightForm, refusedWeight } from '../../../../lib/server/weights.js';
import type { Actions, PageServerLoad } from './$types';

// Add weight (the weight page spec's form): in the person's unit, now by default.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	return { unit: weightUnitName(profile.weightUnit), values: newWeightValues(profile.timeZone) };
};

export const actions: Actions = {
	default: async (event) => {
		const profile = await profileOf(event);
		const form = readWeightForm(await event.request.formData(), weightUnitName(profile.weightUnit), profile.timeZone);
		if (!form.ok || !form.fields) return refusedWeight(form.values, form.errors);
		try {
			await glp(event).logWeight({ weight: form.fields });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/weight');
	}
};
