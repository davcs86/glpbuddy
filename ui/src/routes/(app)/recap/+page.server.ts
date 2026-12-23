import { toHttpError } from '@hom3lab/tenant-kit-server';
import { RECAP_REFUSALS } from '../../../lib/recap.js';
import { refusalFor } from '../../../lib/exports.js';
import { weightUnitName } from '../../../lib/weight.js';
import { glp, profileOrRedirect } from '../../../lib/server/glp.js';
import { recapView } from '../../../lib/server/recap.js';
import { medications } from '../../../lib/server/records.js';
import type { PageServerLoad } from './$types';

// Recap (the recap page spec): the treatment's facts in a fixed order; a refused download comes back with its reason.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	const meds = await medications(event, profile.timeZone);
	try {
		const res = await glp(event).getRecap({});
		return {
			...recapView(res, { unit: weightUnitName(profile.weightUnit), zone: profile.timeZone }),
			canLog: meds.some((m) => !m.archived),
			refusal: refusalFor(RECAP_REFUSALS, event.url.searchParams.get('pdf'))
		};
	} catch (err) {
		throw toHttpError(err);
	}
};
