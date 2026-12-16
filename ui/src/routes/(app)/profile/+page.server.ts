import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code } from '@connectrpc/connect';
import { redirect } from '@sveltejs/kit';
import {
	codeOf,
	glp,
	profileOrRedirect,
	readProfileForm,
	refused,
	zones
} from '../../../lib/server/glp.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
	profile: await profileOrRedirect(event),
	zones: zones()
});

export const actions: Actions = {
	default: async (event) => {
		const form = readProfileForm(await event.request.formData());
		if (!form.ok) return refused(form.values, form.errors);
		try {
			await glp(event).updateProfile({ settings: form.settings });
		} catch (err) {
			if (codeOf(err) === Code.NotFound) redirect(303, '/');
			if (codeOf(err) === Code.InvalidArgument)
				return refused(form.values, { timeZone: 'Choose your time zone from the list' });
			throw toHttpError(err);
		}
		return { saved: true };
	}
};
