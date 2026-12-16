import { redirect } from '@sveltejs/kit';
import { LateState } from '../../../../lib/gen/glpbuddy/v1/glpbuddy_pb.js';
import {
	doseFormData,
	doseWriteFailed,
	matchesFor,
	newValues,
	readDoseForm,
	refusedDose
} from '../../../../lib/server/doses.js';
import { glp, noStore } from '../../../../lib/server/glp.js';
import type { Actions, PageServerLoad } from './$types';

// Log dose (the dose page spec): with no active medication there is nothing to log, so the person adds one first.
export const load: PageServerLoad = async (event) => {
	noStore(event);
	const { zone, medications: all, sites } = await doseFormData(event);
	if (all.length === 0) redirect(303, '/medications/new');
	// The amount comes from the plan when the dose would settle a scheduled one (the dose page spec).
	const matches = await matchesFor(event, all, Date.now(), zone);
	const medications = all.map((m) => ({ ...m, amount: matches[m.id]?.amount ?? m.amount }));
	return {
		medications,
		sites,
		matches,
		values: newValues(medications, sites, zone, event.url.searchParams.get('medication'))
	};
};

export const actions: Actions = {
	default: async (event) => {
		const { zone, medications } = await doseFormData(event);
		const form = readDoseForm(await event.request.formData(), medications, zone);
		if (!form.ok || !form.fields) return refusedDose(form.values, form.errors);
		let asks = false;
		let id = '';
		try {
			const res = await glp(event).logDose({ dose: form.fields });
			asks = res.dose?.lateQuestion?.state === LateState.PENDING;
			id = res.dose?.id ?? '';
		} catch (err) {
			return doseWriteFailed(err, form.values);
		}
		redirect(303, asks ? `/doses/${id}/question` : '/timeline');
	}
};
