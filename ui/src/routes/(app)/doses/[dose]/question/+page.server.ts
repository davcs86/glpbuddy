import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code } from '@connectrpc/connect';
import { error, fail, redirect } from '@sveltejs/kit';
import { LateState } from '../../../../../lib/gen/glpbuddy/v1/glpbuddy_pb.js';
import { GONE } from '../../../../../lib/glp.js';
import { codeOf, glp, noStore, profileOf } from '../../../../../lib/server/glp.js';
import { formatDay, medications, msOf, namesOf } from '../../../../../lib/server/records.js';
import { lateWords } from '../../../../../lib/server/schedules.js';
import type { Actions, PageServerLoad } from './$types';

const weekday = (ms: number, zone: string) =>
	new Intl.DateTimeFormat('en-GB', { timeZone: zone, weekday: 'long' }).format(ms);

// The late-or-early question (the dose page spec), after Save or from Home; a dose with no pending question is the
// kit's 404, and Home says that the question is no longer open.
export const load: PageServerLoad = async (event) => {
	noStore(event);
	const { timeZone: zone } = await profileOf(event);
	let dose;
	try {
		dose = (await glp(event).getDose({ id: event.params.dose })).dose;
	} catch (err) {
		throw toHttpError(err);
	}
	const q = dose?.lateQuestion;
	if (!dose || q?.state !== LateState.PENDING) error(404, GONE.question);
	return {
		id: dose.id,
		medication: namesOf(await medications(event, zone)).get(dose.medicationId) ?? '',
		words: lateWords(dose),
		usualDay: weekday(msOf(dose.settles?.dueAt) ?? 0, zone),
		keepNext: formatDay(msOf(q.keepNextAt) ?? 0, zone),
		countNext: formatDay(msOf(q.countNextAt) ?? 0, zone)
	};
};

const answers: Record<string, LateState> = { keep: LateState.KEEP, count: LateState.COUNT };

export const actions: Actions = {
	default: async (event) => {
		const answer = (await event.request.formData()).get('answer');
		const state = typeof answer === 'string' ? answers[answer] : undefined;
		if (state === undefined) return fail(400, { errors: { answer: 'Choose one' } });
		try {
			await glp(event).answerLateDose({ doseId: event.params.dose, answer: state });
		} catch (err) {
			if (codeOf(err) === Code.FailedPrecondition) return fail(409, { errors: { form: GONE.question } });
			throw toHttpError(err);
		}
		redirect(303, '/');
	}
};
