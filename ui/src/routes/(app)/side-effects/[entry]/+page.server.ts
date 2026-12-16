import { toHttpError } from '@hom3lab/tenant-kit-server';
import { redirect, type RequestEvent } from '@sveltejs/kit';
import { glp, profileOf, profileOrRedirect } from '../../../../lib/server/glp.js';
import {
	ownNames,
	readSideEffectForm,
	refusedSideEffect,
	sideEffectValues
} from '../../../../lib/server/sideEffects.js';
import type { Actions, PageServerLoad } from './$types';

async function entry(event: RequestEvent<{ entry: string }>) {
	try {
		return (await glp(event).getSideEffect({ id: event.params.entry })).sideEffect;
	} catch (err) {
		throw toHttpError(err);
	}
}

// Edit side effect: another person's entry, or none, is the kit's 404.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	const s = await entry(event);
	return { id: event.params.entry, own: await ownNames(event), values: sideEffectValues(s, profile.timeZone) };
};

export const actions: Actions = {
	save: async (event) => {
		const profile = await profileOf(event);
		const own = await ownNames(event);
		const form = readSideEffectForm(
			await event.request.formData(),
			profile.timeZone,
			'edit',
			own.map((n) => n.id)
		);
		if (!form.ok || !form.edit) return refusedSideEffect(form.values, form.errors);
		try {
			await glp(event).updateSideEffect({ id: event.params.entry, sideEffect: form.edit });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/side-effects');
	},
	delete: async (event) => {
		try {
			await glp(event).deleteSideEffect({ id: event.params.entry });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/side-effects');
	}
};
