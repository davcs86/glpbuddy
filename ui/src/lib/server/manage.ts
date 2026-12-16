import { toHttpError } from '@hom3lab/tenant-kit-server';
import type { RequestEvent } from '@sveltejs/kit';
import { server } from './api.js';
import { USER_LIST_LIMIT } from './constants.js';

/** The disabled people the administrator may erase, by id and username only. */
export async function disabledPeople(event: RequestEvent): Promise<{ id: string; username: string }[]> {
	try {
		const { users } = await server().api.forRequest(event).admin.listUsers({ limit: USER_LIST_LIMIT });
		return users.filter((u) => u.disabled).map((u) => ({ id: u.id, username: u.username }));
	} catch (err) {
		throw toHttpError(err);
	}
}
