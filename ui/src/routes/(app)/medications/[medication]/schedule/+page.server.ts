import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code } from '@connectrpc/connect';
import { error, fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { GONE } from '../../../../../lib/glp.js';
import { codeOf, glp, noStore, profileOf } from '../../../../../lib/server/glp.js';
import { formatDay, localFields, medications, msOf } from '../../../../../lib/server/records.js';
import {
	positionWords,
	readScheduleForm,
	scheduleValues,
	type ScheduleValues
} from '../../../../../lib/server/schedules.js';
import { formatAmount } from '../../../../../lib/dose.js';
import type { Actions, PageServerLoad } from './$types';

/** The active medication of the route, its schedule (null when none) and the person's zone. */
async function scheduled(event: RequestEvent<{ medication: string }>) {
	const { timeZone: zone } = await profileOf(event);
	const m = (await medications(event, zone)).find((x) => x.id === event.params.medication);
	if (!m || m.archived) error(404, m ? GONE.medication : 'Not Found');
	try {
		return { zone, m, schedule: (await glp(event).getSchedule({ medicationId: m.id })).schedule ?? null };
	} catch (err) {
		if (codeOf(err) === Code.NotFound) return { zone, m, schedule: null };
		throw toHttpError(err);
	}
}

// Schedule (the schedule page spec): a new schedule starts today at this time, every the catalogue's usual
// interval, one open-ended step at the strength given when the medication was added.
export const load: PageServerLoad = async (event) => {
	noStore(event);
	const { zone, m, schedule } = await scheduled(event);
	let values: ScheduleValues;
	let comingUp: string[] = [];
	try {
		if (schedule) {
			values = scheduleValues(schedule, m.unit);
			const res = await glp(event).listUpcoming({ medicationId: m.id, pageSize: 3 });
			comingUp = res.occurrences.map(
				(o) => `${formatDay(msOf(o.dueAt) ?? 0, zone)} ${formatAmount(o.plannedAmountMinor, o.unit)}`
			);
		} else {
			const entry = m.catalogId
				? (await glp(event).listCatalog({})).entries.find((e) => e.id === m.catalogId)
				: undefined;
			const now = localFields(Date.now(), zone);
			values = {
				interval: String(entry?.usualIntervalDays ?? (m.route === 'oral' ? 1 : 7)),
				start: now.date,
				time: now.time,
				steps: [{ amount: m.strength, doses: '' }],
				step: '1',
				taken: '0',
				remind: true,
				second: ''
			};
		}
	} catch (err) {
		throw toHttpError(err);
	}
	return {
		medication: { id: m.id, name: m.name, unit: m.unit },
		zone,
		values,
		saved: schedule !== null,
		paused: schedule?.paused ?? false,
		position: schedule ? positionWords(schedule) : '',
		comingUp
	};
};

export const actions: Actions = {
	save: async (event) => {
		const { zone, m } = await scheduled(event);
		const form = readScheduleForm(await event.request.formData(), m.unit, zone);
		if (!form.request) return fail(400, { values: form.values, errors: form.errors });
		try {
			await glp(event).putSchedule({ medicationId: m.id, ...form.request });
		} catch (err) {
			if (codeOf(err) === Code.InvalidArgument)
				return fail(400, { values: form.values, message: 'Check the fields with a message.' });
			throw toHttpError(err);
		}
		redirect(303, '/medications');
	},
	pause: async (event) => {
		const { m } = await scheduled(event);
		try {
			await glp(event).pauseSchedule({ medicationId: m.id });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/medications');
	},
	resume: async (event) => {
		const { m } = await scheduled(event);
		try {
			await glp(event).resumeSchedule({ medicationId: m.id });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/medications');
	}
};
