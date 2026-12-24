import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code } from '@connectrpc/connect';
import { fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { server } from '../../../../lib/server/api.js';
import { signOutEverywhere } from '../../../../lib/server/erase.js';
import { codeOf, glp, profileOrRedirect } from '../../../../lib/server/glp.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	await profileOrRedirect(event);
	return { ssoFailed: event.url.searchParams.has('sso'), ssoOffered: server().oidc !== null };
};

async function username(event: RequestEvent) {
	const me = await server().api.forRequest(event).session.whoAmI({});
	return me.user?.username ?? '';
}

export const actions: Actions = {
	erase: async (event) => {
		const typed = String((await event.request.formData()).get('username') ?? '').trim();
		if (typed !== (await username(event)))
			return fail(400, { typed, error: 'That is not your username' });
		try {
			await glp(event).eraseMyRecord({});
		} catch (err) {
			if (codeOf(err) === Code.FailedPrecondition) return { typed, needSso: true };
			throw toHttpError(err);
		}
		await signOutEverywhere(event);
		redirect(303, '/erased');
	},
	sso: async (event) => {
		const oidc = server().oidc;
		const to = oidc ? await oidc.start(event, { tenant: 'erase' }, '/profile/erase/confirm') : null;
		if (!to) return fail(503, { typed: '', needSso: true, error: 'Single sign-on is unavailable, try again soon' });
		redirect(303, to, { external: true });
	}
};
