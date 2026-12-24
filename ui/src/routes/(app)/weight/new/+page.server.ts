import { redirect } from '@sveltejs/kit';
import { weightUnitName } from '../../../../lib/weight.js';
import { glp, profileOf, profileOrRedirect } from '../../../../lib/server/glp.js';
import { entryFailed, keyOf, newKey, withKey } from '../../../../lib/server/submission.js';
import { newWeightValues, readWeightForm, refusedWeight } from '../../../../lib/server/weights.js';
import type { Actions, PageServerLoad } from './$types';

// Add weight (the weight page spec's form): in the person's unit, now by default.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	return { key: newKey(), unit: weightUnitName(profile.weightUnit), values: newWeightValues(profile.timeZone) };
};

export const actions: Actions = {
	default: async (event) => {
		const profile = await profileOf(event);
		const data = await event.request.formData();
		const key = keyOf(data);
		const form = readWeightForm(data, weightUnitName(profile.weightUnit), profile.timeZone);
		if (!form.ok || !form.fields) return refusedWeight(form.values, form.errors, key);
		try {
			await glp(event).logWeight({ weight: form.fields }, withKey(key));
		} catch (err) {
			return entryFailed(err, form.values, key);
		}
		redirect(303, '/weight');
	}
};
