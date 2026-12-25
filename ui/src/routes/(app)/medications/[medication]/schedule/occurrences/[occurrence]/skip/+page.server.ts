import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code } from '@connectrpc/connect';
import { error, fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { GONE } from '../../../../../../../../lib/glp.js';
import { codeOf, glp, noStore, profileOf } from '../../../../../../../../lib/server/glp.js';
import { formatDay, medications, msOf } from '../../../../../../../../lib/server/records.js';
import type { Actions, PageServerLoad } from './$types';

/** The pending scheduled dose of the route, or the kit's 404. */
async function pending(event: RequestEvent<{ medication: string; occurrence: string }>) {
	const { timeZone: zone } = await profileOf(event);
	const m = (await medications(event, zone)).find((x) => x.id === event.params.medication);
	if (!m) error(404, 'Not Found');
	try {
		const res = await glp(event).listUpcoming({ medicationId: m.id, pageSize: 200 });
		const o = res.occurrences.find((x) => x.id === event.params.occurrence);
		if (!o) error(404, GONE.dose);
		return { due: formatDay(msOf(o.dueAt) ?? 0, zone) };
	} catch (err) {
		if (codeOf(err) === undefined) throw err;
		throw toHttpError(err);
	}
}

// Skip this dose (the schedule page spec's confirm), reached from Home.
export const load: PageServerLoad = async (event) => {
	noStore(event);
	const { medication, occurrence } = event.params;
	return {
		due: (await pending(event)).due,
		action: `/medications/${medication}/schedule/occurrences/${occurrence}/skip`
	};
};

export const actions: Actions = {
	default: async (event) => {
		try {
			await glp(event).skipOccurrence({ id: event.params.occurrence });
		} catch (err) {
			const code = codeOf(err);
			if (code === Code.FailedPrecondition || code === Code.NotFound)
				return fail(409, { errors: { form: 'This dose is no longer due, so it can’t be skipped.' } });
			throw toHttpError(err);
		}
		redirect(303, '/');
	}
};
