import type { RequestEvent } from '@sveltejs/kit';
import { server } from './api.js';

/** Ends every session of the signed-in person, the calling one last, after their record was erased. */
export async function signOutEverywhere(event: RequestEvent) {
	const session = server().api.forRequest(event).session;
	const { sessions } = await session.listSessions({});
	for (const s of [...sessions].sort((a, b) => Number(a.current) - Number(b.current))) {
		await session.revokeSession({ sessionId: s.id });
	}
}
