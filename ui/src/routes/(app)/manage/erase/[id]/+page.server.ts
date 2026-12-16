import { toHttpError } from '@hom3lab/tenant-kit-server';
import { error, fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { glp, noStore } from '../../../../../lib/server/glp.js';
import { disabledPeople } from '../../../../../lib/server/manage.js';
import type { Actions, PageServerLoad } from './$types';

const find = async (event: RequestEvent) => {
	const who = (await disabledPeople(event)).find((p) => p.id === event.params.id);
	if (!who) error(404, 'That no longer exists');
	return who;
};

export const load: PageServerLoad = async (event) => {
	noStore(event);
	return { who: await find(event) };
};

export const actions: Actions = {
	default: async (event) => {
		const who = await find(event);
		const typed = String((await event.request.formData()).get('username') ?? '').trim();
		if (typed !== who.username) return fail(400, { typed, error: 'That is not their username' });
		try {
			await glp(event).eraseDisabledUserRecord({ userId: who.id });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/manage/erase?erased=1');
	}
};
