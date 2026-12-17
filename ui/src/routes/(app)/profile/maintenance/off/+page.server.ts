import { toHttpError } from '@hom3lab/tenant-kit-server';
import { redirect } from '@sveltejs/kit';
import { freshProfile, glp, noStore, settingsOf } from '../../../../../lib/server/glp.js';
import type { Actions, PageServerLoad } from './$types';

// Turn off maintenance (the profile page spec): the band is not kept.
export const load: PageServerLoad = async (event) => {
	noStore(event);
	await freshProfile(event);
	return {};
};

export const actions: Actions = {
	default: async (event) => {
		const fresh = settingsOf(await freshProfile(event));
		try {
			await glp(event).updateProfile({ settings: { ...fresh, maintenance: undefined } });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/profile');
	}
};
