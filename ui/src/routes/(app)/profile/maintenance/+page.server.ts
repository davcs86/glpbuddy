import { toHttpError } from '@hom3lab/tenant-kit-server';
import { fail, redirect } from '@sveltejs/kit';
import { weightUnitName } from '../../../../lib/weight.js';
import { freshProfile, glp, noStore, profileView, settingsOf } from '../../../../lib/server/glp.js';
import { maintenanceValues, readMaintenanceForm } from '../../../../lib/server/maintenance.js';
import type { Actions, PageServerLoad } from './$types';

// Turn on or edit maintenance (the profile page spec): the band's centre and half-width, as typed.
export const load: PageServerLoad = async (event) => {
	noStore(event);
	const p = await freshProfile(event);
	return { on: p.maintenance !== undefined, values: maintenanceValues(p, weightUnitName(profileView(p).weightUnit)) };
};

export const actions: Actions = {
	default: async (event) => {
		const form = readMaintenanceForm(await event.request.formData());
		// Keyed apart from the Profile form's values and errors: over that page, page.form is shared.
		if (!form.ok) return fail(400, { maintenance: { values: form.values, errors: form.errors } });
		const fresh = settingsOf(await freshProfile(event));
		try {
			await glp(event).updateProfile({ settings: { ...fresh, maintenance: form.input } });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/profile');
	}
};
