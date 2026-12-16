import { redirect } from '@sveltejs/kit';
import {
	doseFormData,
	doseWriteFailed,
	newValues,
	readDoseForm,
	refusedDose
} from '../../../../lib/server/doses.js';
import { glp, noStore } from '../../../../lib/server/glp.js';
import type { Actions, PageServerLoad } from './$types';

// Log dose (the dose page spec): with no active medication there is nothing to log, so the person adds one first.
export const load: PageServerLoad = async (event) => {
	noStore(event);
	const { zone, medications, sites } = await doseFormData(event);
	if (medications.length === 0) redirect(303, '/medications/new');
	return {
		medications,
		sites,
		values: newValues(medications, sites, zone, event.url.searchParams.get('medication'))
	};
};

export const actions: Actions = {
	default: async (event) => {
		const { zone, medications } = await doseFormData(event);
		const form = readDoseForm(await event.request.formData(), medications, zone);
		if (!form.ok || !form.fields) return refusedDose(form.values, form.errors);
		try {
			await glp(event).logDose({ dose: form.fields });
		} catch (err) {
			return doseWriteFailed(err, form.values);
		}
		redirect(303, '/timeline');
	}
};
