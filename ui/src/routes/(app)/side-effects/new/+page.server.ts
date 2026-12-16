import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code } from '@connectrpc/connect';
import { redirect } from '@sveltejs/kit';
import { codeOf, glp, profileOf, profileOrRedirect } from '../../../../lib/server/glp.js';
import {
	newSideEffectValues,
	ownNames,
	readSideEffectForm,
	refusedSideEffect
} from '../../../../lib/server/sideEffects.js';
import type { Actions, PageServerLoad } from './$types';

// Log side effect (the side effects page spec's form): any number of effects, one entry each, now by default.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	return { own: await ownNames(event), values: newSideEffectValues(profile.timeZone) };
};

export const actions: Actions = {
	default: async (event) => {
		const profile = await profileOf(event);
		const own = await ownNames(event);
		const form = readSideEffectForm(
			await event.request.formData(),
			profile.timeZone,
			'log',
			own.map((n) => n.id)
		);
		if (!form.ok || !form.log) return refusedSideEffect(form.values, form.errors);
		try {
			await glp(event).logSideEffects(form.log);
		} catch (err) {
			// A name removed since the form was drawn.
			if (codeOf(err) === Code.NotFound) return refusedSideEffect(form.values, { effect: 'Choose what you felt' });
			throw toHttpError(err);
		}
		redirect(303, '/side-effects');
	}
};
