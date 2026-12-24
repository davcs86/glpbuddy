import { Code } from '@connectrpc/connect';
import { redirect } from '@sveltejs/kit';
import { LateState } from '../../../../lib/gen/glpbuddy/v1/glpbuddy_pb.js';
import {
	doseFormData,
	matchesFor,
	newValues,
	readDoseForm,
	refusedDose
} from '../../../../lib/server/doses.js';
import { codeOf, glp, noStore } from '../../../../lib/server/glp.js';
import { entryFailed, keyOf, newKey, withKey } from '../../../../lib/server/submission.js';
import type { Actions, PageServerLoad } from './$types';

// Log dose (the dose page spec): with no active medication there is nothing to log, so the person adds one first.
export const load: PageServerLoad = async (event) => {
	noStore(event);
	const { zone, medications: all, lastDoses, sites } = await doseFormData(event);
	if (all.length === 0) redirect(303, '/medications/new');
	// The amount comes from the plan when the dose would settle a scheduled one (the dose page spec).
	const matches = await matchesFor(event, all, Date.now(), zone);
	const medications = all.map((m) => ({ ...m, amount: matches[m.id]?.amount ?? m.amount }));
	return {
		key: newKey(),
		medications,
		lastDoses,
		sites,
		matches,
		values: newValues(medications, sites, zone, event.url.searchParams.get('medication'))
	};
};

export const actions: Actions = {
	default: async (event) => {
		const { zone, medications } = await doseFormData(event);
		const data = await event.request.formData();
		const key = keyOf(data);
		const form = await readDoseForm(
			data,
			medications,
			zone,
			async (m) => (await matchesFor(event, [m], Date.now(), zone))[m.id]?.amount ?? m.amount
		);
		if (!form.ok || !form.fields) return refusedDose(form.values, form.errors, key);
		let asks = false;
		let id = '';
		try {
			const res = await glp(event).logDose({ dose: form.fields }, withKey(key));
			asks = res.dose?.lateQuestion?.state === LateState.PENDING;
			id = res.dose?.id ?? '';
		} catch (err) {
			if (codeOf(err) === Code.NotFound) return refusedDose(form.values, { medication: 'Choose a medication' }, key);
			return entryFailed(err, form.values, key);
		}
		redirect(303, asks ? `/doses/${id}/question` : '/timeline');
	}
};
