import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code } from '@connectrpc/connect';
import { fail } from '@sveltejs/kit';
import { codeOf, glp, profileOf, profileOrRedirect } from '../../../lib/server/glp.js';
import { medicationView } from '../../../lib/server/records.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { timeZone } = await profileOrRedirect(event);
	try {
		const res = await glp(event).listMedications({ includeArchived: true });
		const all = res.medications.map((m) => medicationView(m, timeZone));
		const active = all.filter((m) => !m.archived);
		return { active, archived: all.filter((m) => m.archived), full: active.length >= res.maxActive };
	} catch (err) {
		throw toHttpError(err);
	}
};

export const actions: Actions = {
	restore: async (event) => {
		await profileOf(event);
		const id = (await event.request.formData()).get('id');
		try {
			await glp(event).restoreMedication({ id: typeof id === 'string' ? id : '' });
		} catch (err) {
			if (codeOf(err) === Code.FailedPrecondition) return fail(409, { restore: 'Archive one to add another' });
			throw toHttpError(err);
		}
		return { restored: true };
	}
};
