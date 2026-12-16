import { redirect } from '@sveltejs/kit';
import { glp, profileOf, profileOrRedirect } from '../../../../lib/server/glp.js';
import {
	catalogGroups,
	medicationWriteFailed,
	readNewMedication
} from '../../../../lib/server/medications.js';
import { fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	await profileOrRedirect(event);
	return { groups: await catalogGroups(event) };
};

export const actions: Actions = {
	default: async (event) => {
		await profileOf(event);
		const form = readNewMedication(await event.request.formData(), await catalogGroups(event));
		if (!form.ok || !form.request) return fail(400, { values: form.values, errors: form.errors });
		try {
			await glp(event).createMedication(form.request);
		} catch (err) {
			return medicationWriteFailed(err, form.values);
		}
		redirect(303, '/medications');
	}
};
