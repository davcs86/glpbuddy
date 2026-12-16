import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code } from '@connectrpc/connect';
import { redirect } from '@sveltejs/kit';
import { hasRecord } from '../../lib/glp.js';
import {
	codeOf,
	glp,
	noStore,
	profileView,
	readProfileForm,
	refused,
	zones
} from '../../lib/server/glp.js';
import type { Actions, PageServerLoad } from './$types';

// Home: the one card for an account that manages people, the welcome form for a person with no profile yet, else
// the person's home (design spec 7.4; the welcome form lives here so that signing in always lands on /).
export const load: PageServerLoad = async (event) => {
	const { user } = await event.parent();
	if (!hasRecord(user.roles)) return { mode: 'manager' as const };
	noStore(event);
	try {
		const res = await glp(event).getProfile({});
		return { mode: 'home' as const, profile: profileView(res.profile) };
	} catch (err) {
		if (codeOf(err) === Code.NotFound) return { mode: 'welcome' as const, zones: zones() };
		throw toHttpError(err);
	}
};

export const actions: Actions = {
	welcome: async (event) => {
		const form = readProfileForm(await event.request.formData());
		if (!form.ok) return refused(form.values, form.errors);
		try {
			await glp(event).createProfile({ settings: form.settings });
		} catch (err) {
			if (codeOf(err) === Code.InvalidArgument)
				return refused(form.values, { timeZone: 'Choose your time zone from the list' });
			if (codeOf(err) !== Code.AlreadyExists) throw toHttpError(err);
		}
		redirect(303, '/');
	}
};
