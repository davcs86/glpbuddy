import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

// Erasing ends the session, so a person who has one did not erase just now: the page would say what is not so.
export const load: PageServerLoad = async ({ locals, url }) => {
	if ((await locals.user) !== null) redirect(303, '/');
	return { devices: url.searchParams.has('devices') };
};
