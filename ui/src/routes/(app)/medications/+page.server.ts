import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code } from '@connectrpc/connect';
import { fail } from '@sveltejs/kit';
import { codeOf, glp, profileOf, profileOrRedirect } from '../../../lib/server/glp.js';
import { medicationView, namesOf } from '../../../lib/server/records.js';
import { nextDoseViews } from '../../../lib/server/schedules.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { timeZone } = await profileOrRedirect(event);
	try {
		const res = await glp(event).listMedications({ includeArchived: true });
		const all = res.medications.map((m) => medicationView(m, timeZone));
		const active = all.filter((m) => !m.archived);
		const home = await glp(event).getHome({});
		const next = new Map(
			nextDoseViews(home.nextDoses, namesOf(all), timeZone, Date.now()).map((n) => [n.medicationId, n])
		);
		return {
			zone: timeZone,
			active: active.map((m) => ({ ...m, schedule: next.get(m.id) ?? null })),
			archived: all.filter((m) => m.archived),
			full: active.length >= res.maxActive
		};
	} catch (err) {
		throw toHttpError(err);
	}
};

export const actions: Actions = {
	restore: async (event) => {
		await profileOf(event);
		const id = String((await event.request.formData()).get('id') ?? '');
		try {
			await glp(event).restoreMedication({ id });
		} catch (err) {
			if (codeOf(err) === Code.FailedPrecondition) return fail(409, { id, message: 'Archive one to add another' });
			throw toHttpError(err);
		}
		// What the toast says; a schedule that cannot be read now shows its state on the page.
		const { schedule } = await glp(event)
			.getSchedule({ medicationId: id })
			.catch(() => ({ schedule: undefined }));
		return { restored: true, paused: schedule?.paused ?? false };
	}
};
