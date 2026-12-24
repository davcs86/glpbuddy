import { Code } from '@connectrpc/connect';
import { redirect } from '@sveltejs/kit';
import { codeOf, glp, profileOf, profileOrRedirect } from '../../../../lib/server/glp.js';
import {
	newSideEffectValues,
	ownNames,
	readSideEffectForm,
	refusedSideEffect
} from '../../../../lib/server/sideEffects.js';
import { entryFailed, keyOf, newKey, withKey } from '../../../../lib/server/submission.js';
import type { Actions, PageServerLoad } from './$types';

// Log side effect (the side effects page spec's form): any number of effects, one entry each, now by default.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	return { key: newKey(), own: await ownNames(event), values: newSideEffectValues(profile.timeZone) };
};

export const actions: Actions = {
	default: async (event) => {
		const profile = await profileOf(event);
		const own = await ownNames(event);
		const data = await event.request.formData();
		const key = keyOf(data);
		const form = readSideEffectForm(
			data,
			profile.timeZone,
			'log',
			own.map((n) => n.id)
		);
		if (!form.ok || !form.log) return refusedSideEffect(form.values, form.errors, key);
		try {
			await glp(event).logSideEffects(form.log, withKey(key));
		} catch (err) {
			// A name removed since the form was drawn.
			if (codeOf(err) === Code.NotFound) return refusedSideEffect(form.values, { effect: 'Choose what you felt' }, key);
			return entryFailed(err, form.values, key);
		}
		redirect(303, '/side-effects');
	}
};
