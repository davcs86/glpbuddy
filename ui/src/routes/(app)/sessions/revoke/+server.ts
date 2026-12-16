import { toHttpError } from '@hom3lab/tenant-kit-server';
import { error, redirect } from '@sveltejs/kit';
import { server } from '../../../../lib/server/api.js';
import type { RequestHandler } from './$types';

// "Sign out that device" on the account page; the kit's origin guard refuses a cross-site POST.
export const POST: RequestHandler = async (event) => {
	const id = String((await event.request.formData()).get('id') ?? '');
	if (id === '' || id.length > 64) error(400, 'The request is not valid');
	try {
		await server().api.forRequest(event).session.revokeSession({ sessionId: id });
	} catch (err) {
		throw toHttpError(err);
	}
	redirect(303, '/account');
};
