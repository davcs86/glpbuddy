import { disabledPeople } from '../../../../lib/server/manage.js';
import { noStore } from '../../../../lib/server/glp.js';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	noStore(event);
	return { people: await disabledPeople(event), erased: event.url.searchParams.has('erased') };
};
