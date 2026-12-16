import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code } from '@connectrpc/connect';
import { error, fail, redirect } from '@sveltejs/kit';
import { Route } from '../../../../lib/gen/glpbuddy/v1/glpbuddy_pb.js';
import { codeOf, glp, noStore, profileOf } from '../../../../lib/server/glp.js';
import { readCustom } from '../../../../lib/server/medications.js';
import { medications } from '../../../../lib/server/records.js';
import type { RequestEvent } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';

async function medication(event: RequestEvent<{ medication: string }>) {
	const { timeZone } = await profileOf(event);
	const m = (await medications(event, timeZone)).find((x) => x.id === event.params.medication);
	if (!m) error(404, 'Not Found');
	return m;
}

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v : '';
};

// Edit medication (the medications page spec): a custom one's name and values; Archive, or Delete when no dose.
export const load: PageServerLoad = async (event) => {
	noStore(event);
	return { medication: await medication(event) };
};

export const actions: Actions = {
	save: async (event) => {
		const m = await medication(event);
		const form = await event.request.formData();
		const values = { name: text(form, 'name'), halfLife: text(form, 'half_life'), timeToPeak: text(form, 'time_to_peak') };
		const c = readCustom(values);
		if (Object.keys(c.errors).length > 0) return fail(400, { values, errors: c.errors });
		try {
			await glp(event).updateMedication({
				id: m.id,
				custom: {
					name: c.name,
					route: m.route === 'oral' ? Route.ORAL : Route.INJECTION,
					unit: m.unit,
					halfLifeHours: c.halfLifeHours,
					timeToPeakHours: c.timeToPeakHours
				}
			});
		} catch (err) {
			if (codeOf(err) === Code.InvalidArgument)
				return fail(400, { values, errors: { form: 'Check the fields with a message.' } });
			throw toHttpError(err);
		}
		redirect(303, '/medications');
	},
	archive: async (event) => {
		try {
			await glp(event).archiveMedication({ id: event.params.medication });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/medications');
	},
	delete: async (event) => {
		try {
			await glp(event).deleteMedication({ id: event.params.medication });
		} catch (err) {
			if (codeOf(err) === Code.FailedPrecondition)
				return fail(409, { errors: { form: 'A medication with doses can only be archived.' } });
			throw toHttpError(err);
		}
		redirect(303, '/medications');
	}
};
